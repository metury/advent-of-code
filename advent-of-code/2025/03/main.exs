defmodule Joltage do
  def max_index(list, from_end) do
    head = Enum.take(list, length(list) - from_end)
    max = Enum.max(head)
    index = Enum.find_index(head, fn x -> x == max end)
    {max, index}
  end
  def truncute(list, index) do
    Enum.reverse(list)
    |> Enum.take(length(list) - 1 - index)
    |> Enum.reverse
  end
  def current_max(list, from_end, number) do
    {max, index} = max_index(list, from_end)
    l = truncute(list, index)
    {l, number * 10 + max}
  end
  def find_max(list, digits) do
    {_, max} = digits..1//-1
    |> Enum.reduce({list, 0}, fn x, {l, n} -> current_max(l, x-1, n) end)
    max
  end
end

IO.puts("Year 2025 day 3 - Lobby")

if {:ok, content} = File.read("INPUT") do
	{first, second} = String.trim(content)
	|> String.split("\n")
  |> Enum.map(fn x -> String.graphemes(x)
      |> Enum.map(&Integer.parse/1)
      |> Enum.map(fn {x, _} -> x end)
    end)
  |> Enum.map(fn list -> {Joltage.find_max(list, 2), Joltage.find_max(list, 12)} end)
  |> Enum.reduce({0,0}, fn {f, s}, {acc1, acc2} -> {acc1 + f, acc2 + s} end)
	IO.puts("Part 1: #{first}")
	IO.puts("Part 2: #{second}")
end
