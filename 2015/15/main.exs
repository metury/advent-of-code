IO.puts("Year 2015 day 15 - Science for Hungry People")

if {:ok, content} = File.read("INPUT") do
	ingredients = Regex.scan(~r/[a-zA-Z]+\: capacity (\-{0,1}[0-9]+), durability (\-{0,1}[0-9]+), flavor (\-{0,1}[0-9]+), texture (\-{0,1}[0-9]+), calories (\-{0,1}[0-9]+)/, content)
	|> Enum.map(fn [_ | values] -> Enum.map(values, fn val -> if {x, _} = Integer.parse(val) do x end end) end)
	combinations = for x <- 0..100, y <- 0..100-x, z <- 0..100-x-y, do: [x,y,z, 100-x-y-z]
	result = Enum.map(combinations, fn x -> Enum.zip(x, ingredients)
	|> Enum.map(fn {mul, list} -> Enum.map(list, fn a -> a * mul end) end) end)
	|> Enum.map(fn x -> Enum.zip_with(x, fn [a,b,c,d] -> a + b + c + d end) end)
	|> Enum.map(fn x -> Enum.map(x, fn a -> Enum.max([0,a]) end) end)
	|> Enum.map(fn [a,b,c,d,_] -> a*b*c*d end)
	|> Enum.max
	IO.puts("Part 1: #{result}")
	{result, _} = Enum.map(combinations, fn x -> Enum.zip(x, ingredients)
	|> Enum.map(fn {mul, list} -> Enum.map(list, fn a -> a * mul end) end) end)
	|> Enum.map(fn x -> Enum.zip_with(x, fn [a,b,c,d] -> a + b + c + d end) end)
	|> Enum.map(fn x -> Enum.map(x, fn a -> Enum.max([0,a]) end) end)
	|> Enum.map(fn [a,b,c,d,e] -> {a*b*c*d, e} end)
	|> Enum.filter(fn {_, calories} -> calories == 500 end)
	|> Enum.max_by(fn {score, _} -> score end)
	IO.puts("Part 2: #{result}")
end
