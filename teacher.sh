#!/bin/bash

INTERVIEW_NUM=$(cat mystery/streets/Buckingham_Place | grep "SEE INTERVIEW #" | tr -dc '0-9\n')
echo "$INTERVIEW_NUM"
cat interviews/interview-"$INTERVIEW_NUM"
SUSPECTS=$(cat ./mystery/vehicles | grep -A5 'L337*' | grep -A4 -B1 'Honda' | grep -A3 -B2 'Blue' | grep -B4 'Height: 6')
echo "$SUSPECTS"
grep "$MAIN_SUSPECT" ./mystery/memberships/AAA ./mystery/memberships/Delta_SkyMiles ./mystery/memberships/Museum_of_Bash_History ./mystery/memberships/Terminal_City_Library | wc -l
