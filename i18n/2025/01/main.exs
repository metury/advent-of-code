IO.puts("Year 2025 puzzle 01 - Length limits on messaging platforms")

if {:ok, content} = File.read("INPUT") do
	String.trim(content)
	|> String.split("\n")
	|> Enum.map(fn x -> {String.length(x), byte_size x} end)
	|> Enum.map(fn {tweet, sms} -> cond do
		tweet <= 140 and sms <= 160 ->
			13
		tweet <= 140 ->
			7
		sms <= 160 ->
			11
		true ->
			0
		end
	end)
	|> Enum.sum
	|> IO.inspect
end
