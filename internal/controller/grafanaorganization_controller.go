package controller

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"

	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/giantswarm/observability-operator/api/v1alpha2"
	"github.com/giantswarm/observability-operator/internal/mapper"
	"github.com/giantswarm/observability-operator/internal/predicates"
	"github.com/giantswarm/observability-operator/pkg/config"
	"github.com/giantswarm/observability-operator/pkg/domain/organization"
	"github.com/giantswarm/observability-operator/pkg/grafana"
	grafanaclient "github.com/giantswarm/observability-operator/pkg/grafana/client"
	"github.com/giantswarm/observability-operator/pkg/metrics"
)

// GrafanaOrganizationReconciler reconciles a GrafanaOrganization object
type GrafanaOrganizationReconciler struct {
	client.Client
	Scheme *runtime.Scheme

	grafanaURL         *url.URL
	finalizerHelper    FinalizerHelper
	grafanaClientGen   grafanaclient.GrafanaClientGenerator
	cfg                config.Config
	organizationMapper *mapper.OrganizationMapper
}

func SetupGrafanaOrganizationReconciler(mgr manager.Manager, cfg config.Config, grafanaClientGen grafanaclient.GrafanaClientGenerator) error {
	r := &GrafanaOrganizationReconciler{
		Client:             mgr.GetClient(),
		Scheme:             mgr.GetScheme(),
		grafanaURL:         cfg.Grafana.URL,
		finalizerHelper:    NewFinalizerHelper(mgr.GetClient(), v1alpha2.GrafanaOrganizationFinalizer),
		grafanaClientGen:   grafanaClientGen,
		cfg:                cfg,
		organizationMapper: mapper.NewOrganizationMapper(),
	}

	return r.SetupWithManager(mgr)
}

//+kubebuilder:rbac:groups=observability.giantswarm.io,resources=grafanaorganizations,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=observability.giantswarm.io,resources=grafanaorganizations/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=observability.giantswarm.io,resources=grafanaorganizations/finalizers,verbs=update
//+kubebuilder:rbac:groups=core,resources=secrets,verbs=get;list;watch;create;update;patch
//+kubebuilder:rbac:groups=apps,resources=deployments,verbs=patch,namespace=monitoring,resourceNames=grafana-mcp

// Reconcile is part of the main Kubernetes reconciliation loop which aims to
// move the current state of the GrafanaOrganization closer to the desired state.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.16.0/pkg/reconcile
func (r *GrafanaOrganizationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("organization", req.Name)
	ctx = log.IntoContext(ctx, logger)

	logger.Info("started reconciling Grafana Organization")
	defer logger.Info("finished reconciling Grafana Organization")

	grafanaOrganization := &v1alpha2.GrafanaOrganization{}
	err := r.Get(ctx, req.NamespacedName, grafanaOrganization)
	if err != nil {
		if client.IgnoreNotFound(err) != nil {
			return ctrl.Result{}, fmt.Errorf("failed to get GrafanaOrganization: %w", err)
		}

		return ctrl.Result{}, nil
	}

	grafanaAPI, err := r.grafanaClientGen.GenerateGrafanaClient(ctx, r.Client, r.grafanaURL)
	if err != nil {
		// Without its admin Secret, Grafana is gone, and the organization with it.
		if !grafanaOrganization.DeletionTimestamp.IsZero() && apierrors.IsNotFound(err) {
			logger.Info("Grafana admin secret not found, releasing the finalizer without deleting the organization from Grafana", "error", err.Error())
			if err := r.configureJWTOrgMappingSecret(ctx); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to configure JWT org mapping secret: %w", err)
			}
			if err := r.finalizerHelper.EnsureRemoved(ctx, grafanaOrganization); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to remove finalizer: %w", err)
			}
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("failed to generate Grafana client: %w", err)
	}

	grafanaService := grafana.NewService(grafanaAPI, r.cfg)

	// Handle deleted grafana organizations
	if !grafanaOrganization.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, r.reconcileDelete(ctx, grafanaService, grafanaOrganization)
	}

	// Handle non-deleted grafana organizations
	return r.reconcileCreate(ctx, grafanaService, grafanaOrganization)
}

// SetupWithManager sets up the controller with the Manager.
func (r *GrafanaOrganizationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	grafanaPodPredicate, err := predicate.LabelSelectorPredicate(
		metav1.LabelSelector{
			MatchLabels: map[string]string{
				"app.kubernetes.io/instance": "grafana",
			},
		})
	if err != nil {
		return fmt.Errorf("failed to create grafana pod label selector predicate: %w", err)
	}

	err = ctrl.NewControllerManagedBy(mgr).
		Named("grafanaorganization").
		For(&v1alpha2.GrafanaOrganization{}).
		// Watch for grafana pod's status changes
		Watches(
			&v1.Pod{},
			handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, obj client.Object) []reconcile.Request {
				logger := log.FromContext(ctx)
				var organizations v1alpha2.GrafanaOrganizationList

				err := mgr.GetClient().List(ctx, &organizations)
				if err != nil {
					logger.Error(err, "failed to list grafana organization CRs")
					return []reconcile.Request{}
				}

				// Sort organizations by orgID to ensure the order is deterministic.
				// This is important to prevent incorrect ordering of organizations on grafana restarts.
				slices.SortStableFunc(organizations.Items, func(i, j v1alpha2.GrafanaOrganization) int {
					// if both orgs have a nil orgID, they are equal
					// if one org has a nil orgID, it is higher than the other as it was not created in Grafana yet
					if i.Status.OrgID == 0 && j.Status.OrgID == 0 {
						return 0
					} else if i.Status.OrgID == 0 {
						return 1
					} else if j.Status.OrgID == 0 {
						return -1
					}
					return cmp.Compare(i.Status.OrgID, j.Status.OrgID)
				})

				// Reconcile all grafana organizations when the grafana pod is recreated
				requests := make([]reconcile.Request, 0, len(organizations.Items))
				for _, organization := range organizations.Items {
					requests = append(requests, reconcile.Request{
						NamespacedName: types.NamespacedName{
							Name: organization.Name,
						},
					})
				}
				return requests
			}),
			builder.WithPredicates(grafanaPodPredicate, predicates.GrafanaPodRecreatedPredicate{}),
		).
		Complete(r)
	if err != nil {
		return fmt.Errorf("failed to build controller: %w", err)
	}

	return nil
}

// reconcileCreate ensures the Grafana organization described in GrafanaOrganization CR is created in Grafana.
// This function is also responsible for:
// - Adding the finalizer to the CR
// - Updating the CR status field
// - Renaming the Grafana Main Org.
func (r GrafanaOrganizationReconciler) reconcileCreate(ctx context.Context, grafanaService *grafana.Service, grafanaOrganization *v1alpha2.GrafanaOrganization) (ctrl.Result, error) { // nolint:unparam
	// Add finalizer first if not set to avoid the race condition between init and delete.
	finalizerAdded, err := r.finalizerHelper.EnsureAdded(ctx, grafanaOrganization)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to ensure finalizer is added: %w", err)
	}
	if finalizerAdded {
		return ctrl.Result{}, nil
	}

	logger := log.FromContext(ctx)

	// Determine initial status based on current state
	orgStatus := metrics.OrgStatusPending
	if grafanaOrganization.Status.OrgID > 0 {
		orgStatus = metrics.OrgStatusActive
	}

	// Convert to domain object
	organization := r.organizationMapper.FromGrafanaOrganization(grafanaOrganization)

	// Create or update the grafana organization. Status.DisplayName is the last name we
	// successfully applied; the Grafana service uses it to distinguish a CR rename from
	// a stale orgID pointing to someone else's org.
	updatedID, err := grafanaService.ConfigureOrganization(ctx, organization, grafanaOrganization.Status.DisplayName)
	if err != nil {
		// Set error status and update metric before returning
		orgStatus = metrics.OrgStatusError
		updateGrafanaOrganizationInfoMetric(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, grafanaOrganization.Status.OrgID, orgStatus)
		return ctrl.Result{}, fmt.Errorf("failed to configure grafanaOrganization: %w", err)
	}

	// Update CR status if anything was changed
	if grafanaOrganization.Status.OrgID != updatedID || grafanaOrganization.Status.DisplayName != grafanaOrganization.Spec.DisplayName {
		logger.Info("updating grafanaOrganization status")
		grafanaOrganization.Status.OrgID = updatedID
		grafanaOrganization.Status.DisplayName = grafanaOrganization.Spec.DisplayName

		err = r.Client.Status().Update(ctx, grafanaOrganization)
		if err != nil {
			orgStatus = metrics.OrgStatusError
			updateGrafanaOrganizationInfoMetric(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, grafanaOrganization.Status.OrgID, orgStatus)
			return ctrl.Result{}, fmt.Errorf("failed to update grafanaOrganization status: %w", err)
		}
		orgStatus = metrics.OrgStatusActive
		logger.Info("updated grafanaOrganization status")
	}

	// Collect all errors to ensure all independent tasks have a chance to run
	var errs []error

	// Configure the organization's datasources and handle status updates
	datasources, err := grafanaService.ConfigureDatasources(ctx, organization)
	if err != nil {
		logger.Error(err, "failed to configure datasources")
		errs = append(errs, fmt.Errorf("configure datasources: %w", err))
	} else {
		// Build the list of configured datasources for the status
		configuredDatasources := make([]v1alpha2.DataSource, len(datasources))
		for i, datasource := range datasources {
			configuredDatasources[i] = v1alpha2.DataSource{
				ID:   datasource.ID,
				Name: datasource.Name,
			}
		}

		// Sort the datasources by ID to ensure consistent ordering
		slices.SortStableFunc(configuredDatasources, func(a, b v1alpha2.DataSource) int {
			return cmp.Compare(a.ID, b.ID)
		})

		// Update the status if the datasources have changed
		if !slices.Equal(grafanaOrganization.Status.DataSources, configuredDatasources) {
			logger.Info("updating datasources in the GrafanaOrganization status")
			grafanaOrganization.Status.DataSources = configuredDatasources
			if err := r.Client.Status().Update(ctx, grafanaOrganization); err != nil {
				logger.Error(err, "failed to update GrafanaOrganization datasources status")
				errs = append(errs, fmt.Errorf("update datasources status: %w", err))
			} else {
				logger.Info("updated datasources in the GrafanaOrganization status")
			}
		}
	}

	err = r.configureGrafanaSSOSettings(ctx, grafanaService)
	if err != nil {
		logger.Error(err, "failed to configure SSO settings")
		errs = append(errs, fmt.Errorf("configure SSO settings: %w", err))
	}

	err = r.configureJWTOrgMappingSecret(ctx)
	if err != nil {
		logger.Error(err, "failed to configure JWT org mapping secret")
		errs = append(errs, fmt.Errorf("configure JWT org mapping secret: %w", err))
	}

	// If any errors occurred, combine them and return
	if len(errs) > 0 {
		orgStatus = metrics.OrgStatusError
		updateGrafanaOrganizationInfoMetric(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, grafanaOrganization.Status.OrgID, orgStatus)
		return ctrl.Result{}, errors.Join(errs...)
	}

	// Set info metrics
	for _, tenant := range grafanaOrganization.Spec.Tenants {
		// for each tenant in the organization, set a metric with tenant name and org id
		metrics.GrafanaOrganizationTenantInfo.WithLabelValues(
			string(tenant.Name),
			fmt.Sprintf("%d", grafanaOrganization.Status.OrgID),
		).Set(1)
	}

	updateGrafanaOrganizationInfoMetric(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, grafanaOrganization.Status.OrgID, orgStatus)

	return ctrl.Result{}, nil
}

// listActiveGrafanaOrganizations retrieves the GrafanaOrganization CRs whose organization exists in
// Grafana and converts them to domain objects. Both the SSO and the JWT org mappings are built from
// this list: Grafana's strict role mapping drops the whole mapping when one org name does not exist.
func (r *GrafanaOrganizationReconciler) listActiveGrafanaOrganizations(ctx context.Context) ([]*organization.Organization, error) {
	organizationList := &v1alpha2.GrafanaOrganizationList{}
	err := r.List(ctx, organizationList)
	if err != nil {
		return nil, fmt.Errorf("failed to list grafana organizations: %w", err)
	}

	organizations := make([]*organization.Organization, 0, len(organizationList.Items))
	for _, org := range organizationList.Items {
		if !org.GetDeletionTimestamp().IsZero() {
			// Skip organizations that are being deleted
			// see https://github.com/giantswarm/observability-operator/pull/525
			continue
		}
		if org.Status.OrgID == 0 {
			// Skip organizations that were not created in Grafana yet
			continue
		}
		// Known limitation, accepted: the rename window. The mapping uses spec.displayName.
		// After a displayName edit, the reconcile of another GrafanaOrganization can write
		// the new name before this CR's own reconcile renames the org in Grafana, or while
		// Grafana rejects the rename. Under strict role mapping, Grafana then drops the
		// whole mapping and every user loses their org roles until the rename succeeds.
		// Skipping CRs where status.displayName != spec.displayName closes the window, but
		// costs two grafana-mcp restarts per rename (org removed, then re-added).
		// The list also comes from the informer cache, so a just-created org can join the
		// mapping one reconcile late.
		organizations = append(organizations, r.organizationMapper.FromGrafanaOrganization(&org))
	}

	return organizations, nil
}

// configureGrafanaSSOSettings configures Grafana SSO settings based on all active GrafanaOrganizations.
// It is a no-op when SSO org mapping is disabled, so the SSO provider settings are never read nor written.
func (r GrafanaOrganizationReconciler) configureGrafanaSSOSettings(ctx context.Context, grafanaService *grafana.Service) error {
	if !r.cfg.Grafana.SSOOrgMappingEnabled {
		log.FromContext(ctx).V(1).Info("skipping SSO configuration, SSO org mapping is disabled")
		return nil
	}

	allOrganizations, err := r.listActiveGrafanaOrganizations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get all organizations for SSO configuration: %w", err)
	}

	err = grafanaService.ConfigureSSOSettings(ctx, allOrganizations)
	if err != nil {
		return fmt.Errorf("failed to configure SSO: %w", err)
	}
	return nil
}

// configureJWTOrgMappingSecret writes the org mapping of all active GrafanaOrganizations to the
// Secret consumed by Grafana's JWT authentication. It is a no-op when the JWT org mapping Secret is disabled.
func (r GrafanaOrganizationReconciler) configureJWTOrgMappingSecret(ctx context.Context) error {
	if !r.cfg.Grafana.JWTOrgMappingSecretEnabled {
		log.FromContext(ctx).V(1).Info("skipping JWT org mapping secret, JWT org mapping secret is disabled")
		return nil
	}

	allOrganizations, err := r.listActiveGrafanaOrganizations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get all organizations for JWT org mapping secret: %w", err)
	}

	err = grafana.ConfigureJWTOrgMappingSecret(ctx, r.Client, r.cfg.Grafana, allOrganizations)
	if err != nil {
		return fmt.Errorf("failed to configure JWT org mapping secret: %w", err)
	}
	return nil
}

// reconcileDelete deletes the grafana organization.
func (r GrafanaOrganizationReconciler) reconcileDelete(ctx context.Context, grafanaService *grafana.Service, grafanaOrganization *v1alpha2.GrafanaOrganization) error {
	logger := log.FromContext(ctx)

	// We do not need to delete anything if there is no finalizer on the grafana organization
	if !controllerutil.ContainsFinalizer(grafanaOrganization, v1alpha2.GrafanaOrganizationFinalizer) {
		return nil
	}

	// Store orgID before deletion for metric cleanup
	orgID := fmt.Sprintf("%d", grafanaOrganization.Status.OrgID)

	// Convert to domain object
	organization := r.organizationMapper.FromGrafanaOrganization(grafanaOrganization)

	// Collect all errors to ensure all cleanup tasks have a chance to run
	var errs []error

	err := grafanaService.DeleteOrganization(ctx, organization)
	if err != nil {
		logger.Error(err, "failed to delete grafana organization")
		errs = append(errs, fmt.Errorf("delete organization: %w", err))
	}

	grafanaOrganization.Status.OrgID = 0
	err = r.Client.Status().Update(ctx, grafanaOrganization)
	if err != nil {
		logger.Error(err, "failed to update grafanaOrganization status")
		errs = append(errs, fmt.Errorf("update status: %w", err))
	}

	err = r.configureGrafanaSSOSettings(ctx, grafanaService)
	if err != nil {
		logger.Error(err, "failed to configure SSO settings after deletion")
		errs = append(errs, fmt.Errorf("configure SSO settings: %w", err))
	}

	err = r.configureJWTOrgMappingSecret(ctx)
	if err != nil {
		logger.Error(err, "failed to configure JWT org mapping secret after deletion")
		errs = append(errs, fmt.Errorf("configure JWT org mapping secret: %w", err))
	}

	// Clean up metrics - delete metric series for this organization
	for _, tenant := range grafanaOrganization.Spec.Tenants {
		metrics.GrafanaOrganizationTenantInfo.DeleteLabelValues(string(tenant.Name), orgID)
	}
	metrics.GrafanaOrganizationInfo.DeleteLabelValues(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, orgID, metrics.OrgStatusActive)
	metrics.GrafanaOrganizationInfo.DeleteLabelValues(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, orgID, metrics.OrgStatusPending)
	metrics.GrafanaOrganizationInfo.DeleteLabelValues(grafanaOrganization.Name, grafanaOrganization.Spec.DisplayName, orgID, metrics.OrgStatusError)

	// If any errors occurred during deletion, combine them and return
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	// Finalizer handling needs to come last.
	err = r.finalizerHelper.EnsureRemoved(ctx, grafanaOrganization)
	if err != nil {
		return fmt.Errorf("failed to remove finalizer: %w", err)
	}

	return nil
}

func updateGrafanaOrganizationInfoMetric(organizationName string, displayName string, orgID int64, status string) {
	metrics.GrafanaOrganizationInfo.WithLabelValues(
		organizationName,
		displayName,
		fmt.Sprintf("%d", orgID),
		status,
	).Set(1)
}
