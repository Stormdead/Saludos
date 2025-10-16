# Saludos en Go

## Descripción

Este es un módulo de Go que proporciona funciones para generar mensajes de saludo personalizados de forma aleatoria.

## Archivos del Proyecto

### `greetings.go`
Contiene las funciones principales del módulo:
- **`Hello(name string)`**: Genera un saludo aleatorio para una persona específica. Retorna un mensaje de saludo formateado y un error si el nombre está vacío.
- **`Hellos(names []string)`**: Genera múltiples saludos para una lista de nombres. Retorna un mapa con cada nombre y su saludo correspondiente.
- **`randomFormat()`**: Función auxiliar que selecciona aleatoriamente uno de los formatos de saludo disponibles ("Hola", "Saludos", "Que tal").

### `greetings_test.go`
Contiene las pruebas unitarias del módulo:
- **`TestHelloName`**: Verifica que la función `Hello` retorne un mensaje que contenga el nombre proporcionado.
- **`TestHelloEmpty`**: Verifica que la función `Hello` retorne un error cuando se pasa un nombre vacío.

## Instalación

### Requisitos previos
- Go 1.24.4 o superior instalado en tu sistema

### Pasos de instalación

1. Clona o descarga este repositorio:
```bash
git clone https://github.com/manuel/greetings.git
cd greetings
```

2. Inicializa el módulo (si aún no está inicializado):
```bash
go mod tidy
```

3. Para usar este módulo en otro proyecto, agrega la referencia en tu `go.mod`:
```go
require github.com/manuel/greetings v0.0.0
```

## Uso

### Ejemplo básico - Saludo individual

Crea un archivo `main.go` en tu proyecto:

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/manuel/greetings"
)

func main() {
    // Obtener un saludo para una persona
    message, err := greetings.Hello("María")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(message)
    // Salida posible: "Hola, María Bienvenido"
    // o "Saludos, María!"
    // o "Que tal, María?"
}
```

### Ejemplo - Múltiples saludos

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/manuel/greetings"
)

func main() {
    // Obtener saludos para varias personas
    names := []string{"Juan", "Pedro", "Ana"}
    messages, err := greetings.Hellos(names)
    if err != nil {
        log.Fatal(err)
    }
    
    // Imprimir todos los saludos
    for name, message := range messages {
        fmt.Printf("%s: %s\n", name, message)
    }
    // Salida posible:
    // Juan: Que tal, Juan?
    // Pedro: Hola, Pedro Bienvenido
    // Ana: Saludos, Ana!
}
```

## Ejecutar las Pruebas

Para ejecutar las pruebas unitarias:

```bash
go test
```

Para ver más detalles:

```bash
go test -v
```

## Características

- ✅ Generación aleatoria de formatos de saludo
- ✅ Soporte para saludos individuales y múltiples
- ✅ Manejo de errores para entradas inválidas
- ✅ Pruebas unitarias incluidas

## Licencia

Este proyecto es de código abierto y está disponible para uso educativo.
