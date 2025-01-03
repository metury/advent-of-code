IO.puts("Year 2015 day 20 - Infinite Elves and Infinite Houses")

defmodule Divisors do
	def sum_all(number) do
		Enum.map(1..number, fn x -> if rem(number, x) == 0 do x end end)
		|> Enum.filter(fn x -> x != :nil end)
		|> Enum.sum
	end
end

if {:ok, content} = File.read("INPUT") do
	{number, _} = String.trim(content) |> Integer.parse
	result = Stream.iterate(1, fn x -> x + 1 end)
	|> Enum.reduce_while(1, fn x, acc -> if acc * x < div(number, 10) do {:cont, acc*x} else {:halt, acc*x} end end)
	|>  Divisors.sum_all
	|> IO.inspect
end
