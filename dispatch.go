package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"

	"github.com/shimekukuri/pokedex/internal/pokeClient"
)

type CallBack struct {
	Description string
	F           func([]string) error
}

type Ctx struct {
	page    int
	pokedex map[string]pokeClient.PokemonDTO
}

func (this *Ctx) incrementPage() {
	this.page = this.page + 1
}

func (this *Ctx) decrementPage() {
	if this.page == 0 {
		return
	}
	this.page = this.page - 1
}

type Dispatcher struct {
	ctx    Ctx
	client pokeClient.PokeClient
}

func NewDispatch() Dispatcher {
	return Dispatcher{
		ctx:    Ctx{page: 0, pokedex: make(map[string]pokeClient.PokemonDTO, 10)},
		client: pokeClient.NewPokeClient(),
	}
}

func (this *Dispatcher) Dispatch(args []string) error {
	v := reflect.ValueOf(this)
	t := v.Type()

	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)

		if len(m.Name) < 4 {
			continue
		}

		prefix := m.Name[:3]
		cmdName := m.Name[4:]

		if len(args) > 0 && prefix == "CMD" && cmdName == args[0] {
			meth := v.Method(i)

			result := meth.Call(nil)

			if len(result) > 0 {
				cb, ok := result[0].Interface().(CallBack)
				if ok && cb.F != nil {
					return cb.F(args[1:])
				}
			}
		}
	}
	return nil
}

func (this *Dispatcher) CMD_pokedex() CallBack {
	return CallBack{
		Description: "Show a list of caught pokemon",
		F: func(_ []string) error {
			for k, _ := range this.ctx.pokedex {
				fmt.Printf("-%s\n", k)
			}
			return nil
		},
	}
}

func (this *Dispatcher) CMD_exit() CallBack {
	return CallBack{
		Description: "Exits the Repl",
		F: func(_ []string) error {
			_, e := fmt.Println("Closing the Pokedex... Goodbye!")
			if e != nil {
				//Skiped
			}
			os.Exit(0)
			return nil
		},
	}
}

func (this *Dispatcher) CMD_help() error {
	v := reflect.ValueOf(this)
	t := v.Type()

	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)

		if m.Name == "CMD_help" {
			fmt.Print("Prints out this prompt\n")
			continue
		}

		if len(m.Name) <= 4 {
			continue
		}

		prefix := m.Name[:3]
		cmdName := m.Name[4:]

		if prefix == "CMD" {
			meth := v.Method(i)
			result := meth.Call(nil)
			resZero := result[0]
			fieldVal := resZero.FieldByName("Description")
			_, err := fmt.Printf("%s: %s\n", cmdName, fieldVal.Interface())
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (this *Dispatcher) CMD_map() CallBack {
	return CallBack{
		Description: "Look things up in the map",
		F: func(_ []string) error {
			err := this.mapRaw()
			if err != nil {
				return err
			}
			this.ctx.incrementPage()

			return nil
		},
	}
}

func (this *Dispatcher) CMD_mapb() CallBack {
	return CallBack{
		Description: "Look backawards in the map",
		F: func(_ []string) error {
			this.ctx.decrementPage()
			err := this.mapRaw()
			return err
		},
	}
}

func (this *Dispatcher) CMD_catch() CallBack {
	return CallBack{
		Description: "Catch some pokemon",
		F: func(args []string) error {
			fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
			p, err := this.client.Pokemon(args[0])
			if err != nil {
				return err
			}
			rate := rand.Float64() * (float64(p.BaseExperience) * 0.01)
			if rate < 0.5 {
				fmt.Println("Try Again")
				return nil
			}
			fmt.Printf("You caught %s!\n", args[0])
			this.ctx.pokedex[args[0]] = p

			return nil
		},
	}
}

func (this *Dispatcher) CMD_explore() CallBack {
	return CallBack{
		Description: "Explores an area",
		F: func(arg []string) error {
			val, err := this.client.LocationArea(arg[0])
			if err != nil {
				return err
			}
			fmt.Println(val)
			return nil
		},
	}
}

func (this *Dispatcher) CMD_inspect() CallBack {
	return CallBack{
		Description: "Look at pokemon you've caught",
		F: func(arg []string) error {
			val, ok := this.ctx.pokedex[arg[0]]
			if !ok {
				fmt.Println("You have not caught this pokemon")
				return nil
			}
			fmt.Printf("Name: %s\n", val.Name)
			fmt.Printf("Height:  %v\n", val.Height)
			return nil
		},
	}
}

func (this *Dispatcher) mapRaw() error {
	pagination := pokeClient.Pagination{
		Limit:  20,
		Offset: this.ctx.page,
	}
	val, err := this.client.LocationAreas(&pagination)
	if err != nil {
		return err
	}
	for _, e := range val.Results {
		fmt.Println(e.Name)
	}
	return nil
}
