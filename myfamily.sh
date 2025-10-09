#!/bin/bash
rel=$(curl -s https://acad.learn2earn.ng/assets/superhero/all.json | jq -r --arg id "$HERO_ID" '.[] | select((.id|tostring)==$id) | .connections.relatives')
printf '%b\n' "$rel"

