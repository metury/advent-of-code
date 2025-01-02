IO.puts("Year 2015 day 14 - Reindeer Olympics")

seconds = 2503

if {:ok, content} = File.read("INPUT") do
	result = Regex.scan(~r/([a-zA-Z]+) can fly ([0-9]+) km\/s for ([0-9]+) seconds, but then must rest for ([0-9]+) seconds./, content)
	|> Enum.map(fn [_, name, speed, time, rest] -> {name, Integer.parse(speed), Integer.parse(time), Integer.parse(rest)} end)
	|> Enum.map(fn {name, {speed, _}, {time, _}, {rest, _}} -> {name, speed, time, rest, speed * time, time + rest} end)
	|> Enum.map(fn {_, speed, time, _, distance, duration} -> div(seconds, duration) * distance + Enum.min([rem(seconds,duration), time]) * speed end)
	|> Enum.max()
	IO.puts("Part 1: #{result}")
end
