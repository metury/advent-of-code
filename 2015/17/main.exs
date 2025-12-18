IO.puts("Year 2015 day 17 - No Such Thing as Too Much")

defmodule Jugs do
	def fit(size, jugs, []) do
		if size == 150 do
			[jugs]
		else
			[]
		end
	end

	def fit(size, jugs, [h | t]) do
		if size <= 150 do
			fit(size + h, jugs ++ [h], t) ++ fit(size, jugs, t)
		else
			[]
		end
	end

	def fit(jugs) do
		fit(0, [], jugs)
	end
end

if {:ok, content} = File.read("INPUT") do
	jugs = Regex.scan(~r/[0-9]+/, content) |> Enum.map(fn [nr] -> if {value, _} = Integer.parse(nr) do value end end)
	IO.puts("Part 1: #{length(Jugs.fit(jugs))}")
	[{_, parts}] = Jugs.fit(jugs) |> Enum.group_by(&length/1) |> Enum.take(1)
	IO.puts("Part 2: #{length(parts)}")
end
