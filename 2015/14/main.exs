IO.puts("Year 2015 day 14 - Reindeer Olympics")

defmodule Race do
	def winner(reindeers, seconds) do
		reindeers
		|> Enum.map(fn {name, speed, time, _, distance, duration} -> {name, div(seconds, duration) * distance + Enum.min([rem(seconds,duration), time]) * speed} end)
		|> Enum.group_by(fn {_, dist} -> dist end)
		|> Enum.max()
	end
end

if {:ok, content} = File.read("INPUT") do
	reindeers = Regex.scan(~r/([a-zA-Z]+) can fly ([0-9]+) km\/s for ([0-9]+) seconds, but then must rest for ([0-9]+) seconds./, content)
	|> Enum.map(fn [_, name, speed, time, rest] -> {name, Integer.parse(speed), Integer.parse(time), Integer.parse(rest)} end)
	|> Enum.map(fn {name, {speed, _}, {time, _}, {rest, _}} -> {name, speed, time, rest, speed * time, time + rest} end)
	{dist, _} = Race.winner(reindeers, 2503)
	IO.puts("Part 1: #{dist}")
	result = 1..2503 |> Enum.map(fn seconds -> Race.winner(reindeers, seconds) end)
	|> Enum.map(fn {_, reindeers} -> Enum.map(reindeers, fn {name, _} -> name end) |> List.flatten |> Enum.sort end)
	|> Enum.group_by(fn name -> name end)
	|> Enum.map(fn {names, list} -> Enum.map(names, fn name -> {name, length(list)} end) |> List.flatten end)
	|> List.flatten
	|> Enum.group_by(fn {name, _} -> name end)
	|> Enum.map(fn {_, distances} -> Enum.map(distances, fn {_, dist} -> dist end) |> Enum.sum end)
	|> Enum.max
	IO.puts("Part 2: #{result}")
end
