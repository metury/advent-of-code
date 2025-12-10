#### Part 1

In the first part start in `[....]` and by *edges* formed by button press find a shortest
path using BFS.

#### Part 2

In the second part define a system of equations and solve them using [highs](https://highs.dev/) for example.

Explicitly run.

```sh
mkdir tmp
rm tmp/*
go run main.go
for file in tmp/*.lp; do highs  --solution_file .sol; done
for file in tmp/*.sol; do grep 'Objective'  | awk '{split(/bin/bash,b); print b[2]}'; done | paste -sd+ | bc
```
```
