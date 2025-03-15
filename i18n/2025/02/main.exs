IO.puts("Year 2025 day 02 - Length limits on messaging platforms")

if {:ok, content} = File.read("INPUT") do
	Regex.scan(~r/([0-9]{4})\-([0-9]{2})\-([0-9]{2})T([0-9]{2}):([0-9]{2}):[0-9]{2}((?:\+|\-)[0-9]{2}):([0-9]{2})/, content)
	|> Enum.map(fn [_ | t] -> t |> Enum.map(fn x -> String.to_integer(x) end) end)
	|> Enum.map(fn [year, month, day, hour, minute, hourdelta, minutedelta] -> {DateTime.new!(Date.new!(year, month, day), Time.new!(hour, minute, 0, 0)), hourdelta, minutedelta} end)
	|> Enum.map(fn {datetime, hourdelta, minutedelta} -> {datetime, if hourdelta < 0 do - hourdelta * 60 * 60 + minutedelta * 60 else - hourdelta * 60 * 60 - minutedelta * 60 end} end)
	|> Enum.map(fn {datetime, delta} -> DateTime.add(datetime, delta, :second) end)
	|> Enum.frequencies
	|> Enum.filter(fn {_, x} -> x >= 4 end)
	|> Enum.take(1)
	|> Enum.map(fn {x, _} -> DateTime.to_iso8601(x, :extended) end)
	|> IO.inspect
end
