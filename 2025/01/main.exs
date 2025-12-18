defmodule Printer do
  def print_result(part, result, time) do
    IO.puts("Part #{part} [#{IO.ANSI.blue()}#{IO.ANSI.bright()}#{time / 1000}ms#{IO.ANSI.reset()}]: #{IO.ANSI.yellow()}#{IO.ANSI.bright()}#{result}#{IO.ANSI.reset()}")
  end
  def print_day(year, day, name) do
    IO.puts("Year #{IO.ANSI.green()}#{IO.ANSI.bright()}#{year}#{IO.ANSI.reset()} day #{IO.ANSI.green()}#{IO.ANSI.bright()}#{day} - #{name}#{IO.ANSI.reset()}")
  end
end

defmodule Stopwatch do
  def time(function) do
    function
    |> :timer.tc
  end
end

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

Printer.print_day(2025, 1, "Secret Entrance")

if {:ok, content} = File.read("INPUT") do
	{time, numbers} = Stopwatch.time(fn -> String.trim(content)
	|> String.split("\n")
  |> Enum.filter(fn x -> String.length(x) > 0 end)
  |> Enum.map(fn x -> String.graphemes(x) end)
  |> Enum.map(fn [x | number] -> [x, Integer.parse(Enum.reduce(number, fn x, acc -> acc <> x end))] end)
  |> Enum.map(fn [x, {number, _}] -> {x, number} end)
  |> Enum.map(fn {x, number} -> if x == "L" do -number else number end end) end)
  {t1, [_, first]} = Stopwatch.time(fn -> numbers
  |> Enum.reduce(Counter.start(), fn number, [acc, counter] -> [Counter.mod(acc + number), Counter.check_zero(acc + number, counter)] end) end)
  {t2, [_, second]} = Stopwatch.time(fn -> numbers
  |> Enum.reduce(Counter.start(), fn number, [acc, counter] -> [Counter.mod(acc + number), Counter.check_click(acc, number, counter)] end) end)
  Printer.print_result(1, first, time + t1)
  Printer.print_result(2, second, time + t2)
end
