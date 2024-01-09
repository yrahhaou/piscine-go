#!/bin/bash

curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq "map(select(.id | contains(${HERO_ID})))" | jq -r '.[].connections.relatives'
