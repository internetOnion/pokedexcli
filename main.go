package main

func main() {
	cfg := config{
		commands: getCommands(),
		Next:     "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0",
		Previous: "",
	}

	startRepl(&cfg)
}
