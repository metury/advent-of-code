defmodule GameOfLife do

	@alive "#"
	@dead " "

	# Get the next state of the board
	def next_generation(board) do
		Enum.with_index(board, fn row, y ->
			Enum.with_index(row, fn cell, x ->
				next_cell_state(cell, live_neighbors(board, x, y))
			end)
		end)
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
