IO.puts("Year 2015 day 19 - Medicine for Rudolph")

defmodule Substitute do
	def single_rule(string, %{:from => from, :to => to}) do
		0..String.length(string)-String.length(from)
		|> Enum.map(fn x -> x..x+String.length(from) - 1 end)
		|> Enum.filter(fn a..b -> String.slice(string, a..b) == from end)
		|> Enum.map(fn a..b -> if a == 0 do "" <> to <> String.slice(string, b+1..String.length(string)) else String.slice(string, 0..a-1) <> to <> String.slice(string, b+1..String.length(string)) end end)
		|> Enum.sort
		|> Enum.dedup
	end

	def all_rules(string, rules) do
		rules
		|> Enum.map(fn rule -> single_rule(string, rule) end)
		|> List.flatten
		|> Enum.sort
		|> Enum.dedup
	end
end

if {:ok, content} = File.read("INPUT") do
	rules = Regex.scan(~r/([a-zA-Z]+) => ([a-zA-Z]+)/, content)
	|> Enum.map(fn [_, from, to] -> %{:from => from, :to => to} end)
	[[_, line]] = Regex.scan(~r/\n([a-zA-Z]+)\n/, content)
	IO.puts("Part 1: #{length Substitute.all_rules(line, rules)}")
	result = Stream.iterate(1, &(&1 + 1))
	|> Enum.reduce_while(["e"], fn x, acc ->
	  list = Enum.map(acc, &(Substitute.all_rules(&1, rules)))
	  |> List.flatten
	  |> Enum.sort
	  |> Enum.dedup
	  |> Enum.filter(&(String.length(&1) > String.length(line)))
		if Enum.member?(list, line) do
		  {:halt, x}
		else
		  {:cont, list}
		end
	  end)
	  IO.puts("Part 2: #{result}")
end
