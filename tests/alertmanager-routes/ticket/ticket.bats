#!/usr/bin/env bats

load ../helper.bash

# Ticket alerts

@test "atlas ticket alerts are delivered only to Team Moose's Github route although atlas is a team" {
  run amtool team=atlas severity=ticket
  assert_line --partial github_moose
  refute_line --partial github_atlas
}

@test "moose ticket alerts are delivered to Github" {
  run amtool team=moose severity=ticket
  assert_line --partial github_moose
  refute_line --partial github_atlas
}

@test "phoenix ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=phoenix severity=ticket
  assert_line github_octopus
}

@test "shield ticket alerts are delivered to Github" {
  run amtool team=shield severity=ticket
  assert_line --partial github_shield
}

@test "rocket ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=rocket severity=ticket
  assert_line github_octopus
}

@test "honeybadger ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=honeybadger severity=ticket
  assert_line github_octopus
}

@test "tenet ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=tenet severity=ticket
  assert_line github_octopus
}

@test "octopus ticket alerts are delivered to Github" {
  run amtool team=octopus severity=ticket
  assert_line github_octopus
}

@test "cabbage ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=cabbage severity=ticket
  assert_line --partial github_octopus
}

@test "tinkerers ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=tinkerers severity=ticket
  assert_line github_octopus
}
