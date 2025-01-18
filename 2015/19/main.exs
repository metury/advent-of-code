IO.puts("Year 2015 day 19 - Medicine for Rudolph")

defmodule Substitute do
	def all(string, %{:from => from, :to => to}) do
		1..String.length(string) - String.length(from)
	end
end

if {:ok, content} = File.read("INPUT") do
	rules = Regex.scan(~r/([a-zA-Z]+) => ([a-zA-Z]+)/, content)
	|> Enum.map(fn [_, from, to] -> %{:from => from, :to => to} end)
	[[_, line]] = Regex.scan(~r/\n([a-zA-Z]+)\n/, content)
	[rule | _] = rules
	Substitute.all(line, rule)
end
