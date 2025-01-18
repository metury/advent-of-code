IO.puts("Year 2015 day 19 - Medicine for Rudolph")

defmodule Substitute do
	def sum_all(number) do
		Enum.map(1..number, fn x -> if rem(number, x) == 0 do x end end)
		|> Enum.filter(fn x -> x != :nil end)
		|> Enum.sum
	end
end

if {:ok, content} = File.read("INPUT") do
	rules = Regex.scan(~r/([a-zA-Z]+) => ([a-zA-Z]+)/, content)
	|> Enum.map(fn [_, from, to] -> %{:from => from, :to => to} end)
	[[_, line]] = Regex.scan(~r/\n([a-zA-Z]+)\n/, content)
end
