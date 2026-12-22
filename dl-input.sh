#!/bin/bash

day=$1
sessiontoken=$2

curl -b "session=$sessiontoken" https://adventofcode.com/2026/day/$day/input > day$day/input.txt

