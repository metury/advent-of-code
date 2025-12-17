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

defmodule QuickMath do
  def my_apply(a, b, operator) do
    case operator do
      "+" -> a + b
      "*" -> a * b
    end
  end
  def string_apply(a, b_string, operator) do
    {b, _} = Integer.parse(b_string)
    my_apply(a, b, operator)
  end
  def row(list) do
    [operator | numbers] = Enum.reverse(list)
    [first | rest] = numbers
    |> Enum.map(fn x -> if {number, _} = Integer.parse(x) do number else 0 end end)
    Enum.reduce(rest, first, fn x, acc -> my_apply(x, acc, operator) end)
  end
  def split(number_and_operator, total) do
    operator = String.at(number_and_operator, String.length(number_and_operator) - 1)
    {number, _} = Integer.parse(Enum.at(String.split(number_and_operator, " "),0))
    [total, number, operator]
  end
  def reduce(lists) do
    [total, current, _] = lists
    |> Enum.reduce([0, 0, "?"], fn x, [total, current, operator] -> 
      if String.length(x) == 0 do [total + current, 0, "?"] else
        if operator == "?" do split(x, total) else
          [total, string_apply(current, x, operator), operator]
        end
      end
      end)
    total + current
  end
end

Printer.print_day(2025, 6, "Trash Compactor")

if {:ok, content} = File.read("INPUT") do
	{t1, first} = Stopwatch.time(fn -> String.split(String.trim(content), "\n")
  |> Enum.map(fn x -> String.split(x, " ")
    |> Enum.filter(fn x -> String.length(x) > 0 end)
    end)
  |> Enum.zip()
  |> Enum.map(&Tuple.to_list/1)
  |> Enum.map(&QuickMath.row/1)
  |> Enum.sum end)
  
  {t2, second} = Stopwatch.time(fn -> String.split(content, "\n")
  |> Enum.map(&String.graphemes/1)
  |> Enum.filter(fn x -> length(x) > 0 end)
  |> Enum.zip()
  |> Enum.map(fn x -> Tuple.to_list(x) |> Enum.join() |> String.trim end)
  |> QuickMath.reduce end)
	Printer.print_result(1, first, t1)
	Printer.print_result(2, second, t2)
end
