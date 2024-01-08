#!/bin/bash 

curl -s https://learn.zone01oujda.ma/assets/superhero/all.json | jq '.[51].name'
