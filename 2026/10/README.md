#### Part 1

Just use BFS for every robot separately. On all inputs they do not intersect.

#### Part 2

Use an approach similar to A*. That is simulate all steps and every time estimate the minimum we would have to spent, then sort this queue with lower bounds.
