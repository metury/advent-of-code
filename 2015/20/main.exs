IO.puts("Year 2015 day 20 - Infinite Elves and Infinite Houses")

defmodule Math do
	def gcd(a, 0), do: a
	def gcd(0, b), do: b
	def gcd(a, b), do: gcd(b, rem(a,b))

	def lcm(0, 0), do: 0
	def lcm(a, b), do: div((a*b), gcd(a,b))
end

defmodule Divisors do
	def sum_all(number) do
		Enum.map(1..number, fn x -> if rem(number, x) == 0 do x end end)
		|> Enum.filter(fn x -> x != :nil end)
		|> Enum.sum
	end
end

if {:ok, content} = File.read("INPUT") do
	{number, _} = String.trim(content) |> Integer.parse
	result = Stream.iterate(1, &(&1 + 1))
	|> Enum.take_while(fn x -> Divisors.sum_all(x) * 10 < number end)
	|> IO.inspect
end
