IO.puts("Year 2015 day 21 - Opening the Turing Lock")

defmodule Computer do
	def move([], _, offset) where offset < 0, do: :end
	def move(_, [], offset) where offset > 0, do: :end
	def move(h, t, 0), do: {:ok, h, t}

	def move([h | head], [t | tail], offset) do
		cond do
			offset > 0 -> move([t] ++ [h] ++ head, tail, offset - 1)
			offset < 0 -> move(head, [h] ++ [t] ++ tail, offset + 1)
		end
	end


	def simulate(head, [h | l], registers) do
		cond do
			Enum.at(h, 0) == "hlf" -> registers[Enum.at(h,1)] = div registers[Enum.at(h,1)] 2
			Enum.at(h, 0) == "tpl" -> registers[Enum.at(h,1)] = registers[Enum.at(h,1)] * 3
			Enum.at(h, 0) == "inc" -> registers[Enum.at(h,1)] = registers[Enum.at(h,1)] + 1
			Enum.at(h, 0) == "jmp"
			Enum.at(h, 0) == "jie"
			Enum.at(h, 0) == "jio"
		end
		simulate([h] ++ head, l, registers)
	end

	def simulate(registers, instructions) do

	end
end

if {:ok, content} = File.read("INPUT") do
	registers = %{"a" => 0, "b" => 0}
	instructions = Regex.scan(~r/(?:(hlf) ([a-b]))|(?:(tpl) ([a-b]))|(?:(inc) ([a-b]))|(?:(jmp) ([\+\-0-9]+))|(?:(jie) ([a-b]), ([\+\-0-9]+))|(?:(jio) ([a-b]), ([\+\-0-9]+))/, content)
	|> Enum.map(fn [_ | l] -> Enum.filter(l, &(String.length(&1) > 0)) end)
	|> IO.inspect
	IO.puts("Part 1: #{}")
	IO.puts("Part 2: #{}")
end
