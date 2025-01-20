IO.puts("Year 2015 day 21 - RPG Simulator 20XX")

weapons = [
	%{:name => "Dagger", :cost => 8, :damage => 4, :armor => 0},
	%{:name => "Shortsword", :cost => 10, :damage => 5, :armor => 0},
	%{:name => "Warhamer", :cost => 25, :damage => 6, :armor => 0},
	%{:name => "Longsword", :cost => 40, :damage => 7, :armor => 0},
	%{:name => "Greataxe", :cost => 74, :damage => 8, :armor => 0}
]

armor = [
	%{:name => "Leather", :cost => 13, :damage => 0, :armor => 1},
	%{:name => "Chainmail", :cost => 31, :damage => 0, :armor => 2},
	%{:name => "Splintmail", :cost => 53, :damage => 0, :armor => 3},
	%{:name => "Bandedmail", :cost => 75, :damage => 0, :armor => 4},
	%{:name => "Platemail", :cost => 102, :damage => 0, :armor => 5}
]

rings = [
	%{:name => "Damage +1", :cost => 25, :damage => 1, :armor => 0},
	%{:name => "Damage +2", :cost => 50, :damage => 2, :armor => 0},
	%{:name => "Damage +3", :cost => 100, :damage => 3, :armor => 0},
	%{:name => "Defense +1", :cost => 20, :damage => 0, :armor => 1},
	%{:name => "Defense +2", :cost => 40, :damage => 0, :armor => 2},
	%{:name => "Defense +3", :cost => 80, :damage => 0, :armor => 3}
]

defmodule RPG do

	@health = 100

	def add_gear(%{:cost => cost, :damage => damage, :armor => armor}) do
		[cost, damage, armor]
	end

	def simulate(hp, damage, armor) do
		weapons
		|> Enum.map()
	end
end

if {:ok, content} = File.read("INPUT") do
	[_, hit_points] = Regex.run(~r/Hit Points: ([0-9]+)/, content)
	{hit_points, _} = Integer.parse(hit_points)
	[_, damage] = Regex.run(~r/Damage: ([0-9]+)/, content)
	{damage, _} = Integer.parse(damage)
	[_, armor] = Regex.run(~r/Armor: ([0-9]+)/, content)
	{armor, _} = Integer.parse(armor)
	IO.inspect([hit_points, damage, armor])
end
