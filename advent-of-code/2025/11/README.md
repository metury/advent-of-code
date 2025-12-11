#### Part 1

First perform a BFS to count number of dependencies which needs to be resolved
before updating value in a vertex.

Then perform second BFS counting the paths and once all dependencies have been resolved
then add it to queue.

#### Part 2

Also count the dependencies. Now in the second step we not just count number of paths
but we count number of paths which do not cross neither `dac` nor `fft`, then only one `dac`
or `fft` and lastly both `dac` and `fft`. Once in vertex, since all dependencies are resolved
we updated numbers and if this vertex is equal to either `dac` or `fft` we switch the
counters appropriately.
