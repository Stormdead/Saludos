package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

//Hello devuelve un saludo para la persona especifica

func Hello(name string) (string, error) {

	if name == "" {
		return name, errors.New("nombre vacio")
	}
	//formatear el saludo con el nombre
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func randomFormat() string {
	formats := []string{
		"Hola, %v Bienvenido",
		"Saludos, %v!",
		"Que tal, %v?",
	}
	return formats[rand.Intn(len(formats))]
}

func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)

	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}
