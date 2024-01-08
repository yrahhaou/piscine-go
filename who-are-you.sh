#!/bin/bash 

curl -s 'https://learn.zone01oujda.ma/assets/superhero/all.json' | jq -r '.[52].name'