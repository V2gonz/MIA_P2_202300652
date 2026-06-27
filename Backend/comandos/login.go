package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/Backend/estructuras"
)


var LoggedUser estructuras.Session

func Login(usr string, pass string, id string) error {
	
	if LoggedUser.Activa {
		return fmt.Errorf("error: ya hay una sesión activa con el usuario '%s'", LoggedUser.Usuario)
	}

	if usr == "" || pass == "" || id == "" {
		return fmt.Errorf("error: los parámetros -usr, -pass e -id son obligatorios")
	}

	
	particionRAM, err := GetMount(id)
	if err != nil {
		return fmt.Errorf("error: la partición con ID %s no está montada", id)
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
	if primerBloque == -1 {
		return fmt.Errorf("error: el archivo users.txt está corrupto o vacío")
	}

	var fb estructuras.FileBlock
	offsetBloqueData := int64(sb.S_block_start) + (int64(primerBloque) * int64(sb.S_block_s))
	file.Seek(offsetBloqueData, 0)
	if err := binary.Read(file, binary.BigEndian, &fb); err != nil {
		return fmt.Errorf("error al leer el bloque de datos de usuarios: %v", err)
	}

	
	contenidoTexto := string(fb.B_content[:usersInode.I_s])

	
	lineas := strings.Split(contenidoTexto, "\n")
	usuarioEncontrado := false

	for _, linea := range lineas {
		if linea == "" {
			continue
		}

		partes := strings.Split(linea, ",")
		
		if len(partes) == 5 && partes[1] == "U" {
			idUsuario := partes[0]
			nombre := partes[3]
			contrasenia := partes[4]

			
			if idUsuario == "0" {
				continue
			}

			
			if nombre == usr && contrasenia == pass {
				usuarioEncontrado = true
				
				
				LoggedUser.Activa = true
				LoggedUser.Usuario = usr
				LoggedUser.IdParticion = id
				LoggedUser.Uid = 1 
				LoggedUser.Gid = 1 

				break
			}
		}
	}

	if !usuarioEncontrado {
		return fmt.Errorf("error: las credenciales son incorrectas o el usuario no existe")
	}

	fmt.Printf("🔒 ¡Sesión iniciada correctamente! Bienvenido, %s.\n", usr)
	return nil
}

//////

func Logout() error {
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa en el sistema")
	}
	
	LoggedUser = estructuras.Session{
		Activa:      false,
		Usuario:     "",
		IdParticion: "",
		Uid:         0,
		Gid:         0,
	}

	fmt.Println("Sesión cerrada exitosamente.")
	return nil
}