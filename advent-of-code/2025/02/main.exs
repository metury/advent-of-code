defmodule Ranges do
  def halves(x) do
    text = "#{x}"
    len = Integer.floor_div(String.length(text), 2)
    bottom = String.slice(text, 0, len)
    top = String.slice(text, len, String.length(text) - 1)
    rem(String.length(text), 2) == 0 and bottom == top
  end
  def divide(text, size) do
    text
    |> String.graphemes()
    |> Enum.chunk_every(size)
    |> Enum.map(&Enum.join/1)
  end
  def repeated(input) do
    text = "#{input}"
    len = String.length(text)
    1..Integer.floor_div(len, 2)
    |> Enum.filter(fn x -> rem(len, x) == 0 end)
    |> Enum.map(fn x -> divide(text, x)
      |> Enum.reduce(["$", true], fn x, [same, state] -> if same == "$" do [x, true] else [x, same == x and state] end end)
    end)
    |> Enum.reduce(false, fn [_, state], acc -> acc or state end)
  end
  def through_range(x, y) do
    x..y
    |> Enum.filter(fn x -> x >= 10 end)
    |> Enum.reduce(0, fn n, acc -> if Ranges.halves(n) do acc + n else acc end end)
  end
  def silly_range(x,y) do
    x..y
    |> Enum.filter(fn x -> x >= 10 end)
    |> Enum.reduce(0, fn n, acc -> if Ranges.repeated(n) do acc + n else acc end end)
  end
end

IO.puts("Year 2025 day 2 - Gift Shop")

if {:ok, content} = File.read("INPUT") do
	[first, second] = String.trim(content)
	|> String.split(",")
  |> Enum.filter(fn x -> String.length(x) > 0 end)
  |> Enum.map(fn x -> String.split(x, "-") |> Enum.map(fn y -> Integer.parse(y) end) end)
  |> Enum.map(fn [{x, _}, {y, _}] -> [Ranges.through_range(x,y), Ranges.silly_range(x,y)] end)
  |> Enum.reduce([0,0], fn [a,b], [acc1, acc2] -> [acc1 + a, acc2 + b] end)
	IO.puts("Part 1: #{first}")
	IO.puts("Part 2: #{second}")
end
