#!/usr/bin/env bats

load ../helper.bash

# Paging alerts on stable-testing pipeline

@test "paging alerts with pipeline=stable-testing are delivered to PagerDuty" {
  run amtool team=foo severity=page pipeline=stable-testing
  assert_line --partial pagerduty-foo
}

@test "paging alerts with all_pipelines=true are delivered to PagerDuty" {
  run amtool team=foo severity=page all_pipelines=true
  assert_line --partial pagerduty-foo
}

@test "notify and ticket alerts with all_pipelines=true are NOT delivered to PagerDuty" {
  for severity in notify ticket; do
    run amtool team=foo severity=$severity all_pipelines=true
    assert_success
    refute_line --partial pagerduty-
    run amtool team=foo severity=$severity all_pipelines=true cancel_if_outside_working_hours=true
    assert_success
    refute_line --partial pagerduty-
  done
}

@test "aliased team paging alerts with pipeline=stable-testing are delivered to PagerDuty" {
  run amtool team=bar severity=page pipeline=stable-testing
  assert_line --partial pagerduty-foo
}

@test "phoenix paging alerts with pipeline=stable-testing page only Team Octopus" {
  run amtool team=phoenix severity=page pipeline=stable-testing
  assert_line --partial pagerduty-octopus
  refute_line --partial pagerduty-phoenix
}

@test "atlas paging alerts page nobody when Team Moose has no token" {
  run amtool team=atlas severity=page pipeline=stable-testing
  refute_line --partial pagerduty-
}

@test "atlas ticket alerts open no issue when there is no moose team" {
  run amtool team=atlas severity=ticket
  refute_line --partial github_
}

@test "octopus paging alerts with pipeline=stable-testing are delivered to Slack" {
  run amtool team=octopus severity=page pipeline=stable-testing
  assert_line --partial team_octopus_slack
}

# Ignored alerts

@test "workload cluster alerts are dropped" {
  run amtool cluster_type=workload_cluster
  assert_line blackhole
}

@test "test cluster alerts are dropped" {
  run amtool cluster_id=t-anything
  assert_line blackhole
}

@test "ClusterUnhealthyPhase alerts are dropped" {
  run amtool alertname=ClusterUnhealthyPhase
  assert_line blackhole
}

@test "WorkloadClusterApp alerts are dropped" {
  run amtool alertname=WorkloadClusterApp
  assert_line blackhole
}

# TODO: this route needs to be fixed as it would match anything which contains a any prefix contained in giantswarm
# e.g. namespace=org-anything would not be dropped as it contains "g"
# fix: namespace!=org-giantswarm,namespace=~"org-.+"
@test "ManagementClusterAppFailed alerts are dropped" {
  run amtool alertname=ManagementClusterAppFailed namespace=org-foo
  assert_line blackhole
}
