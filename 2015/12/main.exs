IO.puts("Year 2015 day 12 - JSAbacusFramework.io")

defmodule JSON do
	def count(content) do
		Regex.scan(~r/\-{0,1}[0-9]+/, content)
		|> Enum.map(fn [x] -> if {val, _ } = Integer.parse(x) do val end end)
		|> Enum.sum
	end

	def compact([]), do: []
	def compact([a, ":\"red\""| l]) when is_integer(a), do: [":\"red\""] ++ compact([a | l])
	def compact([a, b| l]) when is_integer(a) and is_integer(b), do: compact([a + b | l])
	def compact([":\"red\"", ":\"red\""| l]), do: [":\"red\""] ++ compact(l)
	def compact([a | l]), do: [a] ++ compact(l)

	def reduce([]), do: []
	def reduce(["{", a, "}" | l]) when is_integer(a), do: [a] ++ reduce(l)
	def reduce([a | l]), do: [a] ++ reduce(l)

	def remove([]), do: []
	def remove(["{","}" | l]), do: remove(l)
	def remove(["{", ":\"red\"", "}" | l]), do: remove(l)
	def remove(["{", ":\"red\"", a, "}" | l]) when is_integer(a), do: remove(l)
	def remove([a | l]), do: [a] ++ remove(l)

	def compact_reduce(content) do
		values = Regex.scan(~r/\{|\}|(?:\:"red")|(?:\-{0,1}[0-9]+)/, content)
		|> Enum.map(fn [x] -> case Integer.parse(x) do
			{val, _} -> val
			:error -> x
		end end)
		[result] = Stream.iterate(0, &(&1+1))
		|> Enum.reduce_while(values, fn _, val ->
			v = JSON.remove(JSON.reduce(JSON.compact(val)))
			if length(v) > 1 do
				{:cont, v}
			else
				{:halt, v}
			end
		end)
		result
	end
end

if {:ok, content} = File.read("INPUT") do
	IO.puts("Part 1: #{JSON.count(content)}")
	IO.puts("Part 2: #{JSON.compact_reduce(content)}")
end
