#!/bin/bash

curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq "map(select(.id == ${HERO_ID}))" | jq -r '.[].connections.relatives' | sed 's/"//g'
