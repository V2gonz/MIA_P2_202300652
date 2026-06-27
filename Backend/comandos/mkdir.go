package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/Backend/estructuras"
)

// Mkdir crea uno o varios directorios dentro de la partición montada.
func Mkdir(path string, p bool) error {
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa. Debe iniciar sesión primero")
	}

	if path == "" {
		return fmt.Errorf("error: el parámetro -path es obligatorio")
	}

	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	partes := strings.Split(path, "/")
	var carpetas []string
	for _, pth := range partes {
		pth = strings.TrimSpace(pth)
		if pth != "" {
			carpetas = append(carpetas, pth)
		}
	}

	if len(carpetas) == 0 {
		return fmt.Errorf("error: la ruta del directorio no es válida")
	}

	var currentInode int32 = 0
	for _, nombreCarpeta := range carpetas {
		siguienteInodo, encontrado := estructuras.BuscarEnCarpeta(file, &sb, currentInode, nombreCarpeta)
		if encontrado {
			currentInode = siguienteInodo
			continue
		}

		if !p {
			return fmt.Errorf("error: el directorio '%s' no existe y no se activó el parámetro -p", nombreCarpeta)
		}

		nuevoInodo, err := crearDirectorioFisico(file, &sb, currentInode, nombreCarpeta)
		if err != nil {
			return err
		}
		currentInode = nuevoInodo
	}

	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Write(file, binary.BigEndian, sb); err != nil {
		return fmt.Errorf("error al actualizar el superbloque en disco: %v", err)
	}

	fmt.Printf("¡Directorios creados correctamente en la ruta '%s'!\n", path)
	return nil
}
