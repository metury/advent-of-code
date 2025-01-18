IO.puts("Year 2015 day 18 - Like a GIF For Your Yard")

defmodule GameOfLife do

	@alive "#"
	@dead "."

	# Get the next state of the board
	def next_generation(board) do
		Enum.with_index(board, fn row, y ->
			Enum.with_index(row, fn cell, x ->
				next_cell_state(cell, live_neighbors(board, x, y))
			end)
		end)
	end

	def set_corners(board) do
		Enum.with_index(board, fn row, y ->
			Enum.with_index(row, fn cell, x ->
				if (y == 0 or y == 99) and (x == 0 or x == 99) do
					@alive
				else
					cell
				end
			end)
		end)
	end

	def sum(board) do
		board |> Enum.map(fn line -> line |> Enum.reduce(0, fn element, acc -> if element == "#" do acc + 1 else acc end end) end)
		|> Enum.sum
	end

	# Determine the next state of a cell
	defp next_cell_state(@alive, live_neighbors) when live_neighbors in [2, 3], do: @alive
	defp next_cell_state(@dead, 3), do: @alive
	defp next_cell_state(_, _), do: @dead

	# Count live neighbors of a cell
	defp live_neighbors(board, x, y) do
		neighbors =
		for dx <- -1..1, dy <- -1..1, dx != 0 or dy != 0 do
			{x + dx, y + dy}
		end

		neighbors
		|> Enum.filter(fn {nx, ny} -> valid_position?(board, nx, ny) end)
		|> Enum.count(fn {nx, ny} -> cell_alive?(board, nx, ny) end)
	end

	# Check if a position is valid
	defp valid_position?(board, x, y) do
		y >= 0 and y < length(board) and x >= 0 and x < length(Enum.at(board, y))
	end

	# Check if a cell is alive
	defp cell_alive?(board, x, y) do
		Enum.at(Enum.at(board, y), x) == @alive
	end
end

if {:ok, content} = File.read("INPUT") do
	board = String.split(content, "\n") |> Enum.map(fn line -> String.graphemes(line) end)
	result = 1..100 |> Enum.reduce(board, fn _, acc -> GameOfLife.next_generation(acc) end)
	IO.puts("Part 1: #{GameOfLife.sum(result)}")
	board = GameOfLife.set_corners(board)
	result = 1..100 |> Enum.reduce(board, fn _, acc -> GameOfLife.set_corners(GameOfLife.next_generation(acc)) end)
	IO.puts("Part 2: #{GameOfLife.sum(result)}")
end
