#!/usr/bin/env bats

load ../helper.bash

# Ticket alerts

@test "atlas ticket alerts are delivered to Github" {
  run amtool team=atlas severity=ticket
  assert_line --partial github_atlas
}

@test "moose ticket alerts are delivered to Team Atlas's Github route" {
  run amtool team=moose severity=ticket
  assert_line --partial github_atlas
}

@test "phoenix ticket alerts are delivered to Github" {
  run amtool team=phoenix severity=ticket
  assert_line --partial github_phoenix
}

@test "shield ticket alerts are delivered to Github" {
  run amtool team=shield severity=ticket
  assert_line --partial github_shield
}

@test "rocket ticket alerts are delivered to Github" {
  run amtool team=rocket severity=ticket
  assert_line --partial github_rocket
}

@test "honeybadger ticket alerts are delivered to Github" {
  run amtool team=honeybadger severity=ticket
  assert_line --partial github_honeybadger
}

@test "tenet ticket alerts are delivered to Github" {
  run amtool team=tenet severity=ticket
  assert_line --partial github_tenet
}

@test "tenet ticket alerts stay with tenet while tenet is a team" {
  run amtool team=tenet severity=ticket
  assert_line github_tenet
  refute_line --partial github_octopus
}

@test "cabbage ticket alerts are delivered to Team Octopus's Github route" {
  run amtool team=cabbage severity=ticket
  assert_line --partial github_octopus
}
