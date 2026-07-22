package cli

import (
	"reflect"
	"testing"
)

func TestStringSliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_ALLOWED_ORIGINS", "http://env1.com,http://env2.com")

	app := &App{
		Flags: []Flag{
			&StringSliceFlag{
				Name:    "origin",
				EnvVars: []string{"MY_APP_ALLOWED_ORIGINS"},
			},
		},
		Action: func(ctx *Context) error {
			origins := ctx.StringSlice("origin")
			expected := []string{"http://cli-only.com"}
			if !reflect.DeepEqual(origins, expected) {
				t.Errorf("expected %v, got %v", expected, origins)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--origin", "http://cli-only.com"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestIntSliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_PORTS", "80,443")

	app := &App{
		Flags: []Flag{
			&IntSliceFlag{
				Name:    "port",
				EnvVars: []string{"MY_APP_PORTS"},
			},
		},
		Action: func(ctx *Context) error {
			ports := ctx.IntSlice("port")
			expected := []int{8080}
			if !reflect.DeepEqual(ports, expected) {
				t.Errorf("expected %v, got %v", expected, ports)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--port", "8080"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInt64SliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_IDS", "1,2")

	app := &App{
		Flags: []Flag{
			&Int64SliceFlag{
				Name:    "id",
				EnvVars: []string{"MY_APP_IDS"},
			},
		},
		Action: func(ctx *Context) error {
			ids := ctx.Int64Slice("id")
			expected := []int64{3}
			if !reflect.DeepEqual(ids, expected) {
				t.Errorf("expected %v, got %v", expected, ids)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--id", "3"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFloat64SliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_RATES", "1.1,2.2")

	app := &App{
		Flags: []Flag{
			&Float64SliceFlag{
				Name:    "rate",
				EnvVars: []string{"MY_APP_RATES"},
			},
		},
		Action: func(ctx *Context) error {
			rates := ctx.Float64Slice("rate")
			expected := []float64{3.3}
			if !reflect.DeepEqual(rates, expected) {
				t.Errorf("expected %v, got %v", expected, rates)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--rate", "3.3"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUintSliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_UINTS", "1,2")

	app := &App{
		Flags: []Flag{
			&UintSliceFlag{
				Name:    "uint",
				EnvVars: []string{"MY_APP_UINTS"},
			},
		},
		Action: func(ctx *Context) error {
			uints := ctx.UintSlice("uint")
			expected := []uint{3}
			if !reflect.DeepEqual(uints, expected) {
				t.Errorf("expected %v, got %v", expected, uints)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--uint", "3"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUint64SliceFlag_EnvVarAndCLIPresedence(t *testing.T) {
	t.Setenv("MY_APP_UINT64S", "1,2")

	app := &App{
		Flags: []Flag{
			&Uint64SliceFlag{
				Name:    "uint64",
				EnvVars: []string{"MY_APP_UINT64S"},
			},
		},
		Action: func(ctx *Context) error {
			uint64s := ctx.Uint64Slice("uint64")
			expected := []uint64{3}
			if !reflect.DeepEqual(uint64s, expected) {
				t.Errorf("expected %v, got %v", expected, uint64s)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--uint64", "3"})
	if err != nil {
		t.Fatal(err)
	}
}
