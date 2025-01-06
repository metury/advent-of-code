IO.puts("Year 2015 day 02 - I Was Told There Would Be No Math")

if {:ok, content} = File.read("INPUT") do
	input = String.split(content, "\n")
	|> Enum.filter(&(String.length(&1) > 0))
	|> Enum.map(fn line -> String.split(line, "x") |> Enum.map(&(Integer.parse(&1))) end)
	result = input |> Enum.map(fn [{l, _}, {w, _}, {h, _}] -> 2 * l * w + 2 * l * h + 2 * h * w + Enum.min([l*w, l*h, h*w]) end)
	|> Enum.sum
	IO.puts("Part 1: #{result}")
	result = input |> Enum.map(fn [{l, _}, {w, _}, {h, _}] -> l * w * h + 2 * Enum.min([l,w,h]) + 2 * Enum.min([Enum.max([l, w]), Enum.max([l, h]), Enum.max([h, w])]) end)
	|> Enum.sum
	IO.puts("Part 2: #{result}")
end
