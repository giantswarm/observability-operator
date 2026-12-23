#!/usr/bin/env bats

load ../helper.bash

# Paging alerts on testing pipeline

@test "paging alerts with pipeline=testing are NOT delivered to PagerDuty" {
  run amtool team=foo severity=page pipeline=testing
  refute_line pagerduty-foo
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

@test "aliased team paging alerts with pipeline=testing are NOT delivered to PagerDuty" {
  run amtool team=bar severity=page pipeline=testing
  refute_line --partial pagerduty-foo
}

@test "aliased team paging alerts with all_pipelines=true are delivered to PagerDuty" {
  run amtool team=bar severity=page all_pipelines=true
  assert_line --partial pagerduty-foo
}
