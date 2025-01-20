IO.puts("Year 2015 day 21 - RPG Simulator 20XX")



defmodule RPG do
	def weapons() do
		[%{:name => "Dagger", :cost => 8, :damage => 4, :armor => 0},
		%{:name => "Shortsword", :cost => 10, :damage => 5, :armor => 0},
		%{:name => "Warhamer", :cost => 25, :damage => 6, :armor => 0},
		%{:name => "Longsword", :cost => 40, :damage => 7, :armor => 0},
		%{:name => "Greataxe", :cost => 74, :damage => 8, :armor => 0}]
	end

	def armor do
		[%{:name => "Leather", :cost => 13, :damage => 0, :armor => 1},
		%{:name => "Chainmail", :cost => 31, :damage => 0, :armor => 2},
		%{:name => "Splintmail", :cost => 53, :damage => 0, :armor => 3},
		%{:name => "Bandedmail", :cost => 75, :damage => 0, :armor => 4},
		%{:name => "Platemail", :cost => 102, :damage => 0, :armor => 5}]
	end

	def rings do
		[%{:name => "Damage +1", :cost => 25, :damage => 1, :armor => 0},
		%{:name => "Damage +2", :cost => 50, :damage => 2, :armor => 0},
		%{:name => "Damage +3", :cost => 100, :damage => 3, :armor => 0},
		%{:name => "Defense +1", :cost => 20, :damage => 0, :armor => 1},
		%{:name => "Defense +2", :cost => 40, :damage => 0, :armor => 2},
		%{:name => "Defense +3", :cost => 80, :damage => 0, :armor => 3}]
	end

	def stats(), do: %{:cost => 0, :damage => 0, :armor => 0, :health => 100}

	def add_gear(stats, %{:cost => cost, :damage => damage, :armor => armor}) do
		%{:cost => stats.cost + cost, :damage => stats.damage + damage, :armor => stats.armor + armor, :health => stats.health}
	end

	def all() do
		RPG.weapons
		|> Enum.map(&(RPG.add_gear(RPG.stats, &1)))
		|> Enum.map(fn x -> [x] ++ Enum.map(RPG.armor, &(RPG.add_gear(x, &1))) end)
		|> List.flatten
		|> Enum.map(fn x -> [x] ++ Enum.map(RPG.rings, &(RPG.add_gear(x, &1))) end)
		|> List.flatten
		|> Enum.map(fn x -> [x] ++ Enum.map(RPG.rings, &(RPG.add_gear(x, &1))) end)
		|> List.flatten
		|> Enum.sort(&(&1.cost <= &2.cost))
	end

	def damages(stats, hp, damage, armor) do
		{hp / Enum.max([1, stats.damage - armor]), stats.health / Enum.max([1, damage - stats.armor])}
	end

	def win(hp, damage, armor) do
		{result, _} = RPG.all
		|> Enum.map(fn x -> {x.cost, RPG.damages(x, hp, damage, armor)} end)
		|> Enum.filter(fn {_, {boss, my}} -> my >= boss end)
		|> Enum.at(1)
		result
	end

	def defeat(hp, damage, armor) do
		{result, _} = RPG.all
		|> Enum.map(fn x -> {x.cost, RPG.damages(x, hp, damage, armor)} end)
		|> Enum.filter(fn {_, {boss, my}} -> my < boss end)
		|> Enum.at(-1)
		result
	end
end

if {:ok, content} = File.read("INPUT") do
	[_, hp] = Regex.run(~r/Hit Points: ([0-9]+)/, content)
	{hp, _} = Integer.parse(hp)
	[_, damage] = Regex.run(~r/Damage: ([0-9]+)/, content)
	{damage, _} = Integer.parse(damage)
	[_, armor] = Regex.run(~r/Armor: ([0-9]+)/, content)
	{armor, _} = Integer.parse(armor)
	IO.puts("Part 1: #{RPG.win(hp, damage, armor)}")
	IO.puts("Part 2: #{RPG.defeat(hp, damage, armor)}")
end
