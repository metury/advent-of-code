defmodule Joltage do
  def find(list, last) do

  end
  def find_max(list) do
    [last | rest] = Enum.reverse(list)
    first = Enum.reverse(rest)
    max = Enum.max(first)
    id = Enum.find_index(first, fn x -> x == max end)
    second = Enum.reverse(list) |> Enum.take(length(list) - id - 1)
    second_max = Enum.max(second)
    max*10+second_max
  end
  def find_all(list) do
    part = Enum.take(list, length(list) - 12)
    max = find_max(part)
  end
end

IO.puts("Year 2025 day 3 - Lobby")

if {:ok, content} = File.read("INPUT") do
	first = String.trim(content)
	|> String.split("\n")
  |> Enum.map(fn x -> String.graphemes(x)
      |> Enum.map(&Integer.parse/1)
      |> Enum.map(fn {x, _} -> x end)
    end)
  |> Enum.map(fn list -> Joltage.find_max(list) end)
  |> Enum.sum
	IO.puts("Part 1: #{first}")
	IO.puts("Part 2: #{0}")
end
