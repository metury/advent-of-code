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
    |> Enum.filter(fn x -> x >= 10 and Ranges.halves(x) end)
    |> Enum.sum
  end
  def silly_range(x,y) do
    x..y
    |> Enum.filter(fn x -> x >= 10 and Ranges.repeated(x) end)
    |> Enum.sum
  end
end

Printer.print_day(2025, 2, "Gift Shop")

if {:ok, content} = File.read("INPUT") do
	{time, [first, second]} = Stopwatch.time(fn -> String.trim(content)
        |> String.split(",")
  |> Enum.filter(fn x -> String.length(x) > 0 end)
  |> Enum.map(fn x -> String.split(x, "-") |> Enum.map(fn y -> Integer.parse(y) end) end)
  |> Enum.map(fn [{x, _}, {y, _}] -> [Ranges.through_range(x,y), Ranges.silly_range(x,y)] end)
  |> Enum.reduce([0,0], fn [a,b], [acc1, acc2] -> [acc1 + a, acc2 + b] end) end)
	Printer.print_result(1, first, time)
	Printer.print_result(2, second, time)
end
