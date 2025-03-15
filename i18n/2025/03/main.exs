IO.puts("Year 2025 puzzle 03 - Unicode passwords")

defmodule Passwd do
	def number(string) do
		Regex.match?(~r/.*[0-9].*/, string)
	end

	def uppercase(string) do
		Regex.match?(~r/\p{Lu}/u, string)
	end

	def lowercase(string) do
		Regex.match?(~r/\p{Ll}/u, string)
	end

	def nonascii(string) do
		Regex.match?(~r/[^\x00-\x7F]/, string)
	end

	def check(string) do
		uppercase(string) and number(string) and lowercase(string) and nonascii(string)
	end
end

if {:ok, content} = File.read("INPUT") do
	content
	|> String.trim
	|> String.split("\n")
	|> Enum.filter(fn x -> String.length(x) <= 12 and String.length(x) >= 4 end)
	|> Enum.filter(fn x -> Passwd.check(x) end)
	|> Enum.count
	|> IO.inspect
end
