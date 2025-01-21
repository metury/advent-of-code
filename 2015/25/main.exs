IO.puts("Year 2015 day 25 - Let It Snow")

if {:ok, content} = File.read("INPUT") do
	[row, column] = Regex.scan(~r/([0-9]+)/, content)
	|> Enum.map(fn [_, x] -> if {nr, _} = Integer.parse(x) do nr end end)
	result = Stream.iterate(1, &(1 + &1))
	|> Enum.reduce_while({{1,1}, 20151125}, fn _, {{r, c}, acc} ->
		cond do
			r == row and c == column -> {:halt, acc}
			r == 1 -> {:cont, {{c+1,1}, rem(acc * 252533, 33554393)}}
			true -> {:cont, {{r-1, c+1}, rem(acc * 252533, 33554393)}}
		end
	end)
	IO.puts("Part 1: #{result}")
	IO.puts("Part 2: #{}")
end
