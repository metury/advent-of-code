defmodule Counter do
  def check_zero(input, counter) do
    if Integer.mod(input, 100) == 0 do counter + 1 else counter end
  end
  def check_click(acc, number, counter) do
    input = acc + number
    counter = counter + Integer.floor_div(abs(input), 100)
    counter = if input < 0 and acc > 0 do counter + 1 else counter end
    if input == 0 do counter + 1 else counter end
  end
  def mod(input) do
    Integer.mod(input, 100)
  end
  def start() do
    [50, 0]
  end
end

IO.puts("Year 2025 day 1 - Secret Entrance")

if {:ok, content} = File.read("INPUT") do
	numbers = String.trim(content)
	|> String.split("\n")
  |> Enum.filter(fn x -> String.length(x) > 0 end)
  |> Enum.map(fn x -> String.graphemes(x) end)
  |> Enum.map(fn [x | number] -> [x, Integer.parse(Enum.reduce(number, fn x, acc -> acc <> x end))] end)
  |> Enum.map(fn [x, {number, _}] -> {x, number} end)
  |> Enum.map(fn {x, number} -> if x == "L" do -number else number end end)
  [_, first] = numbers
  |> Enum.reduce(Counter.start(), fn number, [acc, counter] -> [Counter.mod(acc + number), Counter.check_zero(acc + number, counter)] end)
  [_, second] = numbers
  |> Enum.reduce(Counter.start(), fn number, [acc, counter] -> [Counter.mod(acc + number), Counter.check_click(acc, number, counter)] end)
	IO.puts("Part 1: #{first}")
	IO.puts("Part 2: #{second}")
end
