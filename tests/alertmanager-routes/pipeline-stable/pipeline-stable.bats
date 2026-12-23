#!/usr/bin/env bats

load ../helper.bash

# Paging alerts on stable pipeline

@test "paging alerts with pipeline=stable delivered to PagerDuty" {
  run amtool team=foo severity=page pipeline=stable
  assert_line --partial pagerduty-foo
}

@test "paging alerts with all_pipelines are delivered to PagerDuty" {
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

# Aliased team paging alerts go to the target team PagerDuty receiver

@test "aliased team paging alerts with pipeline=stable are delivered to PagerDuty" {
  run amtool team=bar severity=page pipeline=stable
  assert_line --partial pagerduty-foo
}

@test "aliased team paging alerts with all_pipelines are delivered to PagerDuty" {
  run amtool team=bar severity=page all_pipelines=true
  assert_line --partial pagerduty-foo
}

@test "non-aliased team paging alerts are NOT delivered to PagerDuty" {
  run amtool team=baz severity=page pipeline=stable
  refute_line --partial pagerduty-foo
}

# Specific Atlas slack conditions

@test "atlas paging alerts are NOT delivered to Slack" {
  run amtool team=atlas severity=page
  refute_line team_atlas_slack
}

@test "atlas notify alerts are delivered to Slack" {
  run amtool team=atlas severity=notify
  assert_line --partial team_atlas_slack
}

# Specific Planeteers slack conditions (Slack-only team, same shape as Atlas)

@test "planeteers paging alerts are NOT delivered to Slack" {
  run amtool team=planeteers severity=page
  refute_line team_planeteers_slack
}

@test "planeteers notify alerts are delivered to Slack" {
  run amtool team=planeteers severity=notify
  assert_line team_planeteers_slack
}

@test "moose paging alerts page Team Moose" {
  run amtool team=moose severity=page pipeline=stable
  assert_line --partial pagerduty-moose
  refute_line --partial pagerduty-atlas
}

@test "atlas paging alerts page only Team Moose although atlas has its own token" {
  run amtool team=atlas severity=page pipeline=stable
  assert_line --partial pagerduty-moose
  refute_line --partial pagerduty-atlas
}

@test "atlas all-pipelines alerts page only Team Moose although atlas has its own token" {
  run amtool team=atlas severity=page all_pipelines=true
  assert_line --partial pagerduty-moose
  refute_line --partial pagerduty-atlas
}

@test "octopus paging alerts page Team Octopus" {
  run amtool team=octopus severity=page pipeline=stable
  assert_line --partial pagerduty-octopus
}

@test "rocket paging alerts page Team Octopus through the default alias" {
  run amtool team=rocket severity=page pipeline=stable
  assert_line --partial pagerduty-octopus
}

@test "tinkerers paging alerts page Team Octopus through the default alias" {
  run amtool team=tinkerers severity=page pipeline=stable
  assert_line --partial pagerduty-octopus
}

@test "phoenix paging alerts page only Team Octopus although phoenix has its own token" {
  run amtool team=phoenix severity=page pipeline=stable
  assert_line --partial pagerduty-octopus
  refute_line --partial pagerduty-phoenix
}

@test "phoenix all-pipelines alerts page only Team Octopus although phoenix has its own token" {
  run amtool team=phoenix severity=page all_pipelines=true
  assert_line --partial pagerduty-octopus
  refute_line --partial pagerduty-phoenix
}

@test "an alias set to null leaves the team's own route" {
  run amtool team=honeybadger severity=page pipeline=stable
  assert_line --partial pagerduty-honeybadger
  refute_line --partial pagerduty-octopus
}

# Specific Octopus slack conditions

@test "octopus paging alerts are NOT delivered to Slack" {
  run amtool team=octopus severity=page pipeline=stable
  refute_line --partial team_octopus_slack
}

@test "rocket paging alerts are NOT delivered to Slack" {
  run amtool team=rocket severity=page pipeline=stable
  refute_line --partial team_octopus_slack
}

@test "octopus notify alerts are delivered to Slack" {
  run amtool team=octopus severity=notify
  assert_line --partial team_octopus_slack
}
