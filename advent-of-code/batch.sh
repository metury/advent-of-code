#!/bin/bash

set -ueo pipefail

for year in $@; do
  cd $year
  for dir in *; do
    if [ -d $dir ]; then
      cd $dir
      if [ -f "INPUT" ]; then
        if [ -f main.go ]; then
          go run main.go
        fi
        if [ -f main.py ]; then
          python3 main.py
        fi
        if [ -f main.exs ]; then
          elixir main.exs
        fi
      else
        echo "Missing INPUT file."
      fi
    fi
    cd ..
  done
  cd ..
done
