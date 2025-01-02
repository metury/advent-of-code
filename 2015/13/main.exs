IO.puts("Year 2015 day 13 - Knights of the Dinner Table")

defmodule Perms do
  def perms([]), do: [[]]

  def perms(l) do
    for h <- l, t <- perms(l -- [h]),
      do: [h|t]
  end
end

defmodule Happiness do
	def compute(_, [_]), do: 0

	def compute(values, [n1, n2 | names]) do
		{_, _, val} = Enum.find(values, fn {n3, n4, _} -> n3 == n1 and n4 == n2 end)
		{_, _, val2} = Enum.find(values, fn {n3, n4, _} -> n3 == n2 and n4 == n1 end)
		val + val2 + compute(values, [n2 | names])
	end

	def happiness(values, names) do
		Perms.perms(names)
		|> Enum.map(fn [h | l] -> Happiness.compute(values, [h |l ] ++ [h]) end)
	end
end

if {:ok, content} = File.read("INPUT") do
	content = Regex.replace(~r/lose\s/, content, "-")
	content = Regex.replace(~r/gain\s/, content, "")

	values = Regex.scan(~r/([a-zA-Z]+) would (\-{0,1}[0-9]+) happiness units by sitting next to ([a-zA-Z]+)./, content)
	|> Enum.map(fn [_, name1, value, name2] -> {name1, name2, if {x, _} = Integer.parse(value) do x else 0 end} end)
	names = Enum.map(values, fn {name	, _, _} -> name end) |> Enum.dedup()
	IO.puts("Part 1: #{Enum.max(Happiness.happiness(values,names))}")

	values = values ++ Enum.map(names, fn name -> [{name, "Me", 0}, {"Me", name, 0}] end) |> List.flatten()
	names = names ++ ["Me"]
	IO.puts("Part 2: #{Enum.max(Happiness.happiness(values,names))}")
end
