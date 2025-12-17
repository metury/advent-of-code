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

defmodule Interval do
  def single_check(number, {from, to}) do
    number >= from and number <= to
  end
  def all_check(number, intervals) do
    intervals
    |> Enum.reduce(false, fn interval, acc -> acc or single_check(number, interval) end)
  end
  def count(intervals) do
    intervals
    |> Enum.map(fn {from, to} -> to - from + 1 end)
    |> Enum.sum
  end
  def overlap({a,b}, {c,d}) do
    cond do
      (b >= c and b <= d) or (a >= c and a <= d) ->
        {min(a,c), max(b,d)}
      (c >= a and c <= b) or (d >= a and d <= b) ->
        {min(a,c), max(b,d)}
      true -> 
        {c,d}
    end
  end
  def reduce(intervals, interval) do
    intervals
    |> Enum.map(fn x -> overlap(interval, x) end)
    |> Enum.uniq
  end
  def reduce_all(intervals) do
    new_intervals = intervals
    |> Enum.reduce(intervals, fn x, acc -> Interval.reduce(acc, x) end)
    if intervals != new_intervals do reduce_all(new_intervals) else new_intervals end
  end
end

Printer.print_day(2025, 5, "Cafeteria")

if {:ok, content} = File.read("INPUT") do
  {time, ranges} = Stopwatch.time(fn -> Regex.scan(~r/([0-9]+)\-([0-9]+)/, content)
  |> Enum.map(fn [_, from, to] -> {Integer.parse(from), Integer.parse(to)} end)
  |> Enum.map(fn {{from, _}, {to, _}} -> {from,to} end) end)

  {t1, first} = Stopwatch.time(fn -> Regex.scan(~r/^([0-9]+)$/m, content)
  |> Enum.map(fn [_, req] -> if {number, _} = Integer.parse(req) do number else -1 end end)
  |> Enum.filter(fn x -> Interval.all_check(x, ranges) end)
  |> Enum.count end)

  {t2, second} = Stopwatch.time(fn -> Interval.count(Interval.reduce_all(ranges)) end)

	Printer.print_result(1, first, time + t1)
	Printer.print_result(2, second, time + t2)
end
