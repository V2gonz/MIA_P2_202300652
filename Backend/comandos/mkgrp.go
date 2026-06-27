package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/Backend/estructuras"
)

func Mkgrp(name string) error {
	
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa en el sistema")
	}
	

	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' tiene permisos para crear grupos")
	}

	if name == "" {
		return fmt.Errorf("error: el parámetro -name es obligatorio")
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

	
	var usersInode estructuras.Inode
	offsetInodoUsers := int64(sb.S_inode_start) + int64(sb.S_inode_s)
	file.Seek(offsetInodoUsers, 0)
	if err := binary.Read(file, binary.BigEndian, &usersInode); err != nil {
		return fmt.Errorf("error al leer el inodo de usuarios: %v", err)
	}

	
	primerBloque := usersInode.I_block[0]
	var fb estructuras.FileBlock
	offsetBloqueData := int64(sb.S_block_start) + (int64(primerBloque) * int64(sb.S_block_s))
	file.Seek(offsetBloqueData, 0)
	if err := binary.Read(file, binary.BigEndian, &fb); err != nil {
		return fmt.Errorf("error al leer el bloque de datos: %v", err)
	}

	
	contenidoTexto := string(fb.B_content[:usersInode.I_s])

	
	lineas := strings.Split(contenidoTexto, "\n")
	contadorGrupos := 0

	for _, linea := range lineas {
		if linea == "" {
			continue
		}

		partes := strings.Split(linea, ",")
		
		if len(partes) == 3 && partes[1] == "G" {
			contadorGrupos++  
			idGrupo := partes[0]
			nombreGrupo := partes[2]

			if idGrupo == "0" {
				continue 
			}

			if nombreGrupo == name {
				return fmt.Errorf("error: el grupo '%s' ya existe en el sistema", name)
			}
		}
	}

	
	nuevoIdGrupo := contadorGrupos + 1
	nuevaLinea := fmt.Sprintf("%d,G,%s\n", nuevoIdGrupo, name)
	
	
	if len(contenidoTexto)+len(nuevaLinea) > 64 {
		return fmt.Errorf("error: se ha excedido el límite de tamaño para el bloque de usuarios (Fase 2 requiere manejo de múltiples bloques)")
	}

	
	contenidoTexto += nuevaLinea
	copy(fb.B_content[:], []byte(contenidoTexto))

	
	usersInode.I_s = int32(len(contenidoTexto))

	
	file.Seek(offsetInodoUsers, 0)
	binary.Write(file, binary.BigEndian, &usersInode)

	
	file.Seek(offsetBloqueData, 0)
	binary.Write(file, binary.BigEndian, &fb)

	fmt.Printf("👥 ¡Grupo '%s' creado exitosamente con ID %d!\n", name, nuevoIdGrupo)
	return nil
}