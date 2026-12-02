package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Struct tags set the JSON key and options. Only exported fields are encoded.
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email,omitempty"` // left out when empty
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	Password  string    `json:"-"` // never encoded
}

func main() {
	u := User{
		ID:        1,
		Name:      "Ana",
		Tags:      []string{"admin"},
		CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		Password:  "secret",
	}

	data, err := json.Marshal(u)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))

	pretty, _ := json.MarshalIndent(u, "", "  ")
	fmt.Println(string(pretty))

	// Unmarshal fills a struct. Unknown keys are ignored, missing keys keep zero values.
	var decoded User
	input := `{"id":2,"name":"Bia","extra":true,"created_at":"2024-05-06T07:08:09Z"}`
	if err := json.Unmarshal([]byte(input), &decoded); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", decoded)

	// Decode into map[string]any when you do not know the shape.
	// Numbers come back as float64.
	var anything map[string]any
	json.Unmarshal([]byte(`{"count": 3, "ok": true}`), &anything)
	fmt.Printf("%v %T\n", anything["count"], anything["count"])

	// Decoder reads from any io.Reader, such as an HTTP body. Encoder writes to an io.Writer.
	dec := json.NewDecoder(strings.NewReader(`{"id":3,"name":"Caio"} {"id":4,"name":"Dani"}`))
	enc := json.NewEncoder(os.Stdout)
	for dec.More() {
		var next User
		if err := dec.Decode(&next); err != nil {
			log.Fatal(err)
		}
		enc.Encode(map[string]any{"id": next.ID, "upper": strings.ToUpper(next.Name)})
	}

	// DisallowUnknownFields turns unexpected keys into an error, useful for strict APIs.
	strict := json.NewDecoder(strings.NewReader(`{"id":5,"nmae":"typo"}`))
	strict.DisallowUnknownFields()
	var typo User
	fmt.Println("strict decode:", strict.Decode(&typo))
}
