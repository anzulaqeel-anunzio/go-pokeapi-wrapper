# PokeAPI Wrapper (Go)

A simple, dependency-free Go client for the [PokeAPI](https://pokeapi.co/).

## Features

-   **Get Pokemon**: Fetch detailed information about a Pokemon by name or ID.
-   **No External Dependencies**: Built using Go's standard `net/http` and `encoding/json`.
-   **Struct Decoding**: Automatically unmarshals JSON responses into Go structs.

## Installation

```bash
go get github.com/anunzio/pokeapi-wrapper
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/anunzio/pokeapi-wrapper/pokeapi"
)

func main() {
	client := pokeapi.NewClient()

	// Get Pokemon by Name
	pikachu, err := client.GetPokemon("pikachu")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Name: %s\n", pikachu.Name)
	fmt.Printf("Height: %d\n", pikachu.Height)
	fmt.Printf("Weight: %d\n", pikachu.Weight)

    // List abilities
    for _, ability := range pikachu.Abilities {
        fmt.Printf("- %s\n", ability.Ability.Name)
    }
}
```

## Contact

Developed for Anunzio International by Anzul Aqeel.
Contact +971545822608 or +971585515742.

## License

MIT


---
### 🔗 Part of the "Ultimate Utility Toolkit"
This tool is part of the **[Anunzio International Utility Toolkit](https://github.com/anzulaqeel-anunzio/ultimate-utility-toolkit)**.
Check out the full collection of **180+ developer tools, scripts, and templates** in the master repository.

Developed for Anunzio International by Anzul Aqeel.
