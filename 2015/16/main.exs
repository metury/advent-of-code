IO.puts("Year 2015 day 16 - Aunt Sue")

defmodule Aunt do
	def values(), do: %{"children" => 3, "cats" => 7, "samoyeds" => 2, "pomeranians" => 3, "akitas" => 0, "vizslas" => 0, "goldfish" => 5, "trees" => 3, "cars" => 2, "perfumes" => 1}

	def exact(item, count), do: Aunt.values[item] == count

	def interval(item, count) do
		cond do
			item == "cats" or item == "trees" -> Aunt.values[item] < count
			item == "pomeranians" or item == "goldfish" -> Aunt.values[item] > count
			true -> Aunt.values[item] == count
		end
	end

	def find(content, checker) do
		String.trim(content)
		|> String.split(~r/Sue [0-9]+\: /)
		|> Enum.filter(fn line -> String.length(line) > 0 end)
		|> Enum.map(fn line -> String.trim(line) |> String.split(", ") |> Enum.map(fn part -> String.split(part, ": ") end) end)
		|> Enum.map(fn line -> Enum.map(line, fn [item, number] -> if {nr, _} = Integer.parse(number) do {item, nr} end end) end)
		|> Enum.reduce_while(1, fn line, acc -> if not Enum.reduce(line, true, fn {item, count}, acc -> acc and checker.(item, count) end) do {:cont, acc + 1} else {:halt, acc} end end)
	end
end

if {:ok, content} = File.read("INPUT") do
	IO.puts("Part 1: #{Aunt.find(content, fn item, count -> Aunt.exact(item, count) end)}")
	IO.puts("Part 2: #{Aunt.find(content, fn item, count -> Aunt.interval(item, count) end)}")
end
