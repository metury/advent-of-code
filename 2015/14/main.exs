IO.puts("Year 2015 day 14 - Reindeer Olympics")

if {:ok, content} = File.read("INPUT") do
	total_time = 2503
	result = Regex.scan(~r/([a-zA-Z]+) can fly ([0-9]+) km\/s for ([0-9]+) seconds, but then must rest for ([0-9]+) seconds./, content)
	|> Enum.map(fn [_, name, speed, time, rest] -> {name, Integer.parse(speed), Integer.parse(time), Integer.parse(rest)} end)
	|> Enum.map(fn {name, {speed, _}, {time, _}, {rest, _}} -> {name, speed, time, rest, speed * time, time + rest} end)
	|> Enum.map(fn {name, speed, time, rest, distance, duration} -> div(total_time, duration) * distance + Enum.min([rem(total_time,duration), time]) * speed end)
	|> Enum.max()
	IO.puts("Part 1: #{result}")
end
