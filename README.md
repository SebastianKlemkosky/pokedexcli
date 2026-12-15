# Pokedex CLI

A command-line Pokedex written in Go as part of the [Boot.dev](https://www.boot.dev/) Backend Developer Path.

The application uses the [PokeAPI](https://pokeapi.co/) to explore locations, catch Pokemon, inspect their stats, and build a personal Pokedex through an interactive command-line interface.

## Features

- Interactive REPL (Read-Eval-Print Loop)
- Browse and explore Pokemon location areas
- Catch Pokemon using a probability-based catching system
- Inspect caught Pokemon's stats, types, height, and weight
- Maintain a personal Pokedex during each session
- Thread-safe, in-memory API response caching
- Automatic cleanup of expired cache entries

## Technologies Used

- Go
- REST API
- HTTP and JSON
- Goroutines and mutexes
- Unit testing

## Getting Started

### Requirements

- Go 1.27.4 or newer
- Internet connection

### Installation

```bash
git clone https://github.com/sebastianklemkosky/pokedexcli.git
cd pokedexcli
go run .
```

## Commands

| Command | Description |
|---|---|
| `help` | Display available commands |
| `map` | Display the next page of location areas |
| `mapb` | Display the previous page of location areas |
| `explore <location>` | Discover Pokemon in a location |
| `catch <pokemon>` | Attempt to catch a Pokemon |
| `inspect <pokemon>` | View a caught Pokemon's information |
| `pokedex` | List all caught Pokemon |
| `exit` | Exit the application |

## Example Usage

```text
Pokedex > catch pikachu
Throwing a Pokeball at pikachu...
pikachu was caught!
You may now inspect it with the inspect command.

Pokedex > inspect pikachu

Pokedex > pokedex
```

## Project Structure

```text
pokedexcli/
├── internal/
│   └── pokecache/
│       ├── pokecache.go
│       └── pokecache_test.go
├── command_catch.go
├── command_exit.go
├── command_explore.go
├── command_help.go
├── command_inspect.go
├── command_map.go
├── command_pokedex.go
├── main.go
├── repl.go
├── repl_test.go
├── go.mod
└── README.md
```

## Caching

API responses are stored in a thread-safe, in-memory cache to reduce unnecessary network requests. A background goroutine periodically removes expired entries using a five-minute cleanup interval.

## Running Tests

```bash
go test ./...
```

## Acknowledgments

- [Boot.dev](https://www.boot.dev/) – Backend development course
- [PokeAPI](https://pokeapi.co/) – Pokemon data
