#!/usr/bin/env bats

load ../helper.bash

# The aliases to octopus apply only where Team Octopus has a PagerDuty token.

@test "phoenix paging alerts page Team Phoenix without the octopus token" {
  run amtool team=phoenix severity=page pipeline=stable
  assert_line --partial pagerduty-phoenix
  refute_line --partial pagerduty-octopus
}

@test "rocket paging alerts page Team Rocket without the octopus token" {
  run amtool team=rocket severity=page pipeline=stable
  assert_line --partial pagerduty-rocket
}

@test "tenet paging alerts page nobody without the octopus token" {
  run amtool team=tenet severity=page pipeline=stable
  refute_line --partial pagerduty-
}

@test "phoenix ticket alerts open Team Phoenix issues without octopus in teams" {
  run amtool team=phoenix severity=ticket
  assert_line github_phoenix
}
