#!/usr/bin/env bats

load ../helper.bash

# Slack for Team Atlas

@test "atlas paging alerts are delivered to Slack" {
  run amtool team=atlas severity=page
  assert_line --partial team_atlas_slack
}

@test "atlas notify alerts are delivered to Slack" {
  run amtool team=atlas severity=notify
  assert_line --partial team_atlas_slack
}

@test "atlas inhibition are not delivered to slack" {
  run amtool team=atlas severity=notify alertname=Inhibition
  assert_line root
}

@test "atlas heartbeats are not delivered to slack" {
  run amtool team=atlas severity=notify alertname=Heartbeat
  assert_line root
}

@test "moose paging alerts are delivered to Team Atlas's Slack" {
  run amtool team=moose severity=page
  assert_line --partial team_atlas_slack
}

@test "moose notify alerts are delivered to Team Atlas's Slack" {
  run amtool team=moose severity=notify
  assert_line --partial team_atlas_slack
}

# Slack for Team Phoenix

@test "phoenix silent sloth alerts are delivered to Team Octopus's Slack" {
  run amtool team=phoenix sloth_severity=page silence=true
  assert_line team_octopus_slack
}

@test "phoenix page alerts are delivered to Team Octopus's Slack" {
  run amtool team=phoenix severity=page
  assert_line team_octopus_slack
}

@test "phoenix notify alerts are delivered to Team Octopus's Slack" {
  run amtool team=phoenix severity=notify
  assert_line team_octopus_slack
}

@test "rocket inhibition alerts are not delivered to slack" {
  run amtool team=rocket severity=notify alertname=Inhibition
  assert_line root
}

@test "honeybadger inhibition alerts are not delivered to slack" {
  run amtool team=honeybadger severity=notify alertname=InhibitionClusterIsNotRunningPrometheusAgent
  assert_line root
}

# Slack for Team Shield

@test "shield page alerts are delivered to slack" {
  run amtool team=shield severity=page
  assert_line team_shield_slack
}

@test "shield notify alerts are delivered to slack" {
  run amtool team=shield severity=notify
  assert_line team_shield_slack
}

# Slack for Team Rocket

@test "rocket page alerts are delivered to Team Octopus's Slack" {
  run amtool team=rocket severity=page
  assert_line team_octopus_slack
}

@test "rocket notify alerts are delivered to Team Octopus's Slack" {
  run amtool team=rocket severity=notify
  assert_line team_octopus_slack
}

# Slack for Team Honeybadger

@test "honeybadger page alerts are delivered to Team Octopus's Slack" {
  run amtool team=honeybadger severity=page
  assert_line team_octopus_slack
}

@test "honeybadger notify alerts are delivered to Team Octopus's Slack" {
  run amtool team=honeybadger severity=notify
  assert_line team_octopus_slack
}

# Slack for Team Octopus

@test "octopus page alerts are delivered to slack" {
  run amtool team=octopus severity=page
  assert_line team_octopus_slack
}

@test "octopus notify alerts are delivered to slack" {
  run amtool team=octopus severity=notify
  assert_line team_octopus_slack
}

@test "cabbage page alerts are delivered to Team Octopus's Slack" {
  run amtool team=cabbage severity=page
  assert_line team_octopus_slack
}

# Slack for Team Planeteers

@test "planeteers page alerts are delivered to slack" {
  run amtool team=planeteers severity=page
  assert_line team_planeteers_slack
}

@test "planeteers notify alerts are delivered to slack" {
  run amtool team=planeteers severity=notify
  assert_line team_planeteers_slack
}

@test "planeteers inhibition are not delivered to slack" {
  run amtool team=planeteers severity=notify alertname=Inhibition
  assert_line root
}

# Slack for Team Tenet and Team Tinkerers (Team Octopus)

@test "tenet notify alerts are delivered to Team Octopus's Slack" {
  run amtool team=tenet severity=notify
  assert_line team_octopus_slack
}

@test "tinkerers notify alerts are delivered to Team Octopus's Slack" {
  run amtool team=tinkerers severity=notify
  assert_line team_octopus_slack
}

# Slack for Flack alerts

@test "flaco alerts are delivered to slack" {
  run amtool alertname=Falco
  assert_line falco_noise_slack
}

@test "flaco alerts with suffix are delivered to slack" {
  run amtool alertname=FalcoAnything
  assert_line falco_noise_slack
}
