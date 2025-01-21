IO.puts("Year 2015 day 24 - It Hangs in the Balance")

defmodule Split do
	def split({first, second, third}, [], part) do
		if Enum.sum(first) == part and Enum.sum(second) == part and Enum.sum(first) == part do
			[{first, second, third}]
		else
			[]
		end
	end

	def split({first, second, third}, [h | numbers], part) do
		if Enum.sum(first) > part or Enum.sum(second) > part or Enum.sum(third) > part do
			[]
		else
			split({first ++ [h], second, third}, numbers, part) ++ split({first, second ++ [h], third}, numbers, part) ++ split({first, second, third ++ [h]}, numbers, part)
		end
	end

	def split(numbers), do: split({[], [], []}, numbers, Enum.sum(numbers) / 3)
end

if {:ok, content} = File.read("INPUT") do
	numbers = Regex.scan(~r/([0-9]+)/, content)
	|> Enum.map(fn [_, x] -> if {nr, _} = Integer.parse(x) do nr end end)
	Split.split(numbers) |> IO.inspect
	IO.puts("Part 1: #{}")
	IO.puts("Part 2: #{}")
end
