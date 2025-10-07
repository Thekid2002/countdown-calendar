#!/bin/bash

# Start your countdown program in the background
/Users/thomas/GolandProjects/countdown-calendar/countdown-calendar &

# Give it a moment to start (optional)
sleep 2

# Open the browser
open -a "Google Chrome" "http://my-countdown-calendar:9173/"
