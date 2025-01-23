IO.puts("Year 2015 day 24 - It Hangs in the Balance")

defmodule Split do
	def singleton(_, [], _), do: []

	def singleton(current, [h], sum) do
		cond do
			Enum.sum(current) + h == sum -> [current ++ [h]]
			true -> []
		end
	end

	def singleton(current, [h | numbers], sum) do
		current_sum = Enum.sum(current)
		cond do
			current_sum == sum -> [current]
			current_sum > sum -> []
			true -> singleton(current ++ [h], numbers, sum) ++ singleton(current, numbers, sum)
		end
	end

	def singleton(numbers, parts), do: singleton([], numbers, Enum.sum(numbers) / parts)

	def find(numbers, parts) do
		singletons = Split.singleton(numbers, parts)
		|> Enum.sort(fn a, b -> length(a) <= length(b) end)
		length = singletons |> Enum.at(0) |> length
		singletons
		|> Enum.filter(fn a -> length(a) <= length end)
		|> Enum.map(&(Enum.product(&1)))
		|> Enum.sort(fn a, b -> a <= b end)
		|> Enum.at(0)
	end
end

if {:ok, content} = File.read("INPUT") do
	numbers = Regex.scan(~r/([0-9]+)/, content)
	|> Enum.map(fn [_, x] -> if {nr, _} = Integer.parse(x) do nr end end)
	IO.puts("Part 1: #{Split.find(numbers, 3)}")
	IO.puts("Part 2: #{Split.find(numbers, 4)}")
end
