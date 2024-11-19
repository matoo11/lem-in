# `lem-in` - Ant Farm Simulation

## Overview

The `lem-in` project is a simulation of an ant farm where ants traverse a colony of rooms connected by tunnels. The goal is to move all ants from a starting room (designated `##start`) to the exit room (`##end`) using the shortest possible path while avoiding collisions and traffic jams. The simulation outputs each move of the ants, showing the progress in each step.

The program reads input data in a specific format, processes the paths, and simulates the movement of ants through the rooms and tunnels. The primary challenge is to calculate the quickest path(s), distribute the ants efficiently, and handle edge cases such as multiple paths or traffic congestion.

## Features

- **Shortest Path Calculation**: The program finds the shortest path(s) from the starting room to the exit.
- **Simultaneous Movement**: Multiple ants can move at once, but no two ants can occupy the same room unless they are at the start or the end.
- **Dynamic Path Selection**: Ants are assigned paths dynamically to minimize traffic jams.
- **Collision Detection**: The program avoids path conflicts, ensuring ants don’t walk into each other.
- **Error Handling**: Proper error messages are shown for invalid data, such as missing start or end rooms, incorrect format, or unreachable rooms.

## Input Format

The input consists of a text file that defines the rooms, tunnels, and ant data. The format includes the following components:

1. **Ant Count**: The number of ants to be moved.
2. **Rooms**: Each room is described by a unique name and coordinates.
3. **Tunnels**: Connections between rooms (indicating that ants can move between these rooms).
4. **Start and End**: Special markers `##start` and `##end` denote the start and end rooms, respectively.

### Example Input

```plaintext
##start
1 23 3
2 16 7
#comment
3 16 3
4 16 5
5 9 3
6 1 5
7 4 8
##end
0 9 5
0-4
0-6
1-3
4-3
5-2
3-5
#another comment
4-2
2-1
7-6
7-2
7-4
6-5
```

- Each room is defined by its name and coordinates (`name x y`).
- Tunnels are described by pairs of room indices (`room1-room2`).
- Comments in the input are prefixed with `#` and are ignored by the program.

### Sample Graph Representation

```
        _________________
       /                 \
  ____[5]----[3]--[1]     |
 /            |    /      |
[6]---[0]----[4]  /       |
 \   ________/|  /        |
  \ /        [2]/________/
  [7]_________/
```

## Program Functionality

### Graph Representation

The system constructs a graph representation of the rooms and tunnels:
- **Rooms**: A room is identified by a unique name and has coordinates.
- **Tunnels**: A tunnel connects two rooms, and ants can move between connected rooms.

### Pathfinding

- **DFS**: The program uses Depth-First Search (DFS) to explore all possible paths from the `##start` room to the `##end` room.
- **Non-conflicting Path Sets**: The program computes all possible paths and selects sets of non-conflicting paths, ensuring that ants can move independently along their assigned paths.

### Ant Simulation

The ants are simulated as follows:
- Each ant is assigned a path from the start to the end.
- Ants move from room to room according to their path, with constraints on room occupancy (one ant per room at a time, except at start and end).
- The simulation runs step by step, displaying the positions of the ants at each turn.

### Output Format

For each simulation step, the program outputs which ants moved and to which rooms. The format is as follows:

```plaintext
number_of_ants
the_rooms
the_links

Lx-y Lz-w Lr-o ...

...
```

Where:
- `L1-3` means Ant 1 has moved to room 3.
- Ants are moved in a way that no two ants occupy the same room simultaneously.

### Error Handling

The program handles several potential errors:
- **Invalid Input**: The program checks for missing or malformed input (e.g., missing start/end rooms, invalid room names, or improper tunnel connections).
- **No Path Found**: If there is no valid path from start to end, the program will output an error message.
- **Conflicting Paths**: The program ensures that ants don’t collide by managing their paths and room occupancy.

### Known Error Cases

1. **Room Names Starting with 'L'**: 
    - If any room starts with the letter 'L', the program will stop execution with an error message.
    
    **Fix**: The program now checks if any room name begins with 'L'. If it does, an error is raised and execution is stopped.

    ### Example:
    ```plaintext
    ERROR: Invalid room name 'Lounge', room names cannot start with 'L'.
    ```

## How to Run

1. **Clone the repository**:
   ```bash
   git clone https://learn.reboot01.com/git/alimahdi/lem-in.git
   cd lem-in
   ```

2. **Run the program**:
   The program takes an input file as an argument:
   ```bash
   go run main.go examples/the_name_of_the_file
   ```

   The input file should contain the room and tunnel definitions as described earlier.

3. **View the simulation output**:
   The program will print the movement of the ants step by step.

## Development Notes

- **Pathfinding Algorithm**: The program uses DFS to find all possible paths from the start to the end. After that, it uses a backtracking approach to find the largest set of non-conflicting paths.
- **Simulation Logic**: Each ant is assigned a path and moves step by step. If a room is occupied, the ant waits for the next available room.
- **Sorting**: The simulation ensures that ants move in order of their IDs to maintain consistency in output formatting.

## Error Messages

- **Invalid Data Format**: If the input file has missing or invalid components, the program will exit with an error message.
- **No Start/End Room**: If the input file does not specify a `##start` or `##end` room, the program will display an error message.
- **Unreachable Rooms**: If there is no valid path from start to end, the program will display an error message and exit.
- **Room Names Starting with 'L'**: If a room name starts with the letter 'L', the program will output an error message and stop execution. This prevents invalid room names from being processed.