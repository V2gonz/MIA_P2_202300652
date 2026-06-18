package comandos

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/reportes"
)

// SesionActiva almacena en la RAM los datos del usuario que inició sesión.
type SesionActiva struct {
	IDUsuario   int32
	IDGrupo     int32
	Usuario     string
	Password    string
	IdParticion string // ID de la partición montada donde está logueado
	Activa      bool
}

// Variable global en RAM para controlar el estado del login
var LoggedUser SesionActiva

// Login valida las credenciales contra el archivo users.txt de la partición formateada.
func Login(user string, pass string, id string) error {
	if LoggedUser.Activa {
		return fmt.Errorf("error: ya existe una sesión activa para el usuario '%s'. Debe cerrarla antes", LoggedUser.Usuario)
	}

	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()


	var sb reportes.Superblock
	file.Seek(int64(particionRAM.Start), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	
	var inodeUsers reportes.Inode
	sizeInode := int32(binary.Size(reportes.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)

	file.Seek(int64(posInodo1), 0)
	if err := binary.Read(file, binary.BigEndian, &inodeUsers); err != nil {
		return fmt.Errorf("error al leer el inodo de usuarios: %v", err)
	}

	// 6. Leer el contenido del archivo desde su bloque de datos (Bloque 1 por defecto en EXT2 simple)
	// Para este punto inicial, se lee el bloque directo número 0 apuntado por el inodo (InodoUsers.I_block[0])
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)

	var fileBlock reportes.FileBlock
	file.Seek(int64(posBloqueDatos), 0)
	if err := binary.Read(file, binary.BigEndian, &fileBlock); err != nil {
		return fmt.Errorf("error al leer el bloque de datos de usuarios: %v", err)
	}

	// Convertir los bytes del bloque a una cadena string limpia
	contenidoRaw := string(fileBlock.B_content[:])
	// Eliminar caracteres nulos al final si los hay
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	// 7. Parsear las líneas de users.txt buscando al usuario
	// El formato es: UID, Tipo (U/G), Grupo/Nombre, [Contraseña opcional si es U]
	lineas := strings.Split(contenidoRaw, "\n")
	usuarioEncontrado := false

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		// Verificar si la línea es un Registro de Usuario ('U') y no de Grupo ('G')
		if len(campos) >= 4 && campos[1] == "U" {
			txtUser := campos[2]
			txtPass := campos[3]

			if txtUser == user && txtPass == pass {
				// ¡Credenciales correctas! Guardamos los datos en la sesión en RAM
				var uid int32
				fmt.Sscanf(campos[0], "%d", &uid)

				LoggedUser.IDUsuario = uid
				LoggedUser.Usuario = user
				LoggedUser.Password = pass
				LoggedUser.IdParticion = id
				LoggedUser.Activa = true
				usuarioEncontrado = true
				break
			}
		}
	}

	if !usuarioEncontrado {
		return fmt.Errorf("error: credenciales incorrectas o el usuario no existe en la partición")
	}

	fmt.Printf("¡Sesión iniciada correctamente! Bienvenido, %s.\n", user)
	return nil
}

// Logout cierra la sesión del usuario actual en el sistema.
func Logout() error {
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa para cerrar")
	}

	fmt.Printf("Cerrando sesión del usuario '%s'...\n", LoggedUser.Usuario)
	LoggedUser = SesionActiva{} // Limpiamos la estructura dejándola en ceros/falso
	fmt.Println("Sesión cerrada exitosamente.")
	return nil
}

// Mkuser crea un nuevo usuario dentro de un grupo existente en el archivo users.txt.
func Mkuser(user string, pass string, grp string) error {
	// 1. Validar que exista una sesión activa
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa. Debe iniciar sesión primero")
	}

	// 2. Validar que el usuario sea estrictamente root
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' tiene permisos para crear usuarios")
	}

	// Validar parámetros obligatorios
	if user == "" || pass == "" || grp == "" {
		return fmt.Errorf("error: los parámetros -user, -pass y -grp son obligatorios")
	}

	// 3. Recuperar datos de la partición montada asociada a la sesión
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	// 4. Abrir el archivo de disco simulado
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	// 5. Leer el Superbloque
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.Start), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	// 6. Leer el Inodo de users.txt (Inodo 1 fijo)
	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)

	file.Seek(int64(posInodo1), 0)
	if err := binary.Read(file, binary.BigEndian, &inodeUsers); err != nil {
		return fmt.Errorf("error al leer el inodo de usuarios: %v", err)
	}

	// 7. Leer el contenido actual del bloque de datos (Bloque 1)
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock

	file.Seek(int64(posBloqueDatos), 0)
	if err := binary.Read(file, binary.BigEndian, &fileBlock); err != nil {
		return fmt.Errorf("error al leer el bloque de datos de usuarios: %v", err)
	}

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	// 8. Parsear las líneas para validar que el usuario no exista, el grupo sí exista y calcular el UID correlativo
	lineas := strings.Split(contenidoRaw, "\n")
	grupoExiste := false
	maxUID := 0

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 3 {
			var idActual int
			fmt.Sscanf(campos[0], "%d", &idActual)

			// Rastrear el ID más alto global para el correlativo de UID
			if idActual > maxUID {
				maxUID = idActual
			}

			// Validar si la línea describe al Grupo buscado ('G')
			if campos[1] == "G" && idActual != 0 && campos[2] == grp {
				grupoExiste = true
			}

			// Validar si el Usuario ya existe ('U')
			if campos[1] == "U" && idActual != 0 && campos[2] == grp && campos[3] == user {
				return fmt.Errorf("error: el usuario '%s' ya existe dentro del grupo '%s'", user, grp)
			}
		}
	}

	// 9. Validar si encontramos el grupo
	if !grupoExiste {
		return fmt.Errorf("error: el grupo '%s' no existe en el sistema. Debe crearlo primero con MKGRP", grp)
	}

	// 10. Construir la nueva línea del usuario con su UID correlativo
	nuevoUID := maxUID + 1
	nuevaLinea := fmt.Sprintf("%d,U,%s,%s,%s\n", nuevoUID, grp, user, pass)

	// Validar límite físico de tamaño (64 bytes)
	if len(contenidoRaw)+len(nuevaLinea) > 64 {
		return fmt.Errorf("error: se ha alcanzado el límite de tamaño (64 bytes) del bloque de usuarios")
	}

	// Combinar el texto antiguo con el nuevo usuario
	nuevoContenidoStr := contenidoRaw + nuevaLinea

	// 11. Guardar y reescribir físicamente en el disco binario
	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	if err := binary.Write(file, binary.BigEndian, nuevoBloque); err != nil {
		return fmt.Errorf("error al escribir el nuevo usuario en el disco: %v", err)
	}

	// Actualizar los metadatos del inodo de usuarios
	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()

	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Usuario '%s' creado exitosamente en el grupo '%s' con el UID: %d!\n", user, grp, nuevoUID)
	return nil
}

// Rmgrp realiza la baja lógica de un grupo cambiando su GID por '0'.
func Rmgrp(name string) error {
	// 1. Validar que exista una sesión activa y que sea el usuario root
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa")
	}
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' puede eliminar grupos")
	}
	if name == "" {
		return fmt.Errorf("error: el nombre del grupo es obligatorio")
	}

	// 2. Recuperar la partición montada en RAM
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	// 3. Abrir el disco binario
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	// 4. Leer Superbloque e Inodo de users.txt (Inodo 1 fijo)
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.Start), 0)
	binary.Read(file, binary.BigEndian, &sb)

	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)
	file.Seek(int64(posInodo1), 0)
	binary.Read(file, binary.BigEndian, &inodeUsers)

	// 5. Leer el bloque de datos de usuarios (Bloque 1 fijo)
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock
	file.Seek(int64(posBloqueDatos), 0)
	binary.Read(file, binary.BigEndian, &fileBlock)

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	// 6. Buscar el grupo y modificar su ID a '0'
	lineas := strings.Split(contenidoRaw, "\n")
	grupoModificado := false
	var nuevasLineas []string

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 3 && campos[1] == "G" {
			// Si coincide el nombre y no está ya eliminado (ID != "0")
			if campos[2] == name && campos[0] != "0" {
				campos[0] = "0" // Cambiar GID a 0 (Baja lógica)
				grupoModificado = true
			}
		}
		// Reconstruir la línea modificada o mantener la original
		nuevasLineas = append(nuevasLineas, strings.Join(campos, ","))
	}

	if !grupoModificado {
		return fmt.Errorf("error: el grupo '%s' no existe o ya fue eliminado", name)
	}

	// 7. Unir de nuevo los registros y guardarlos en el bloque de datos
	nuevoContenidoStr := strings.Join(nuevasLineas, "\n") + "\n"

	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	binary.Write(file, binary.BigEndian, nuevoBloque)

	// Actualizar el inodo de usuarios
	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Grupo '%s' eliminado (baja lógica) de forma exitosa!\n", name)
	return nil
}

// Rmuser realiza la baja lógica de un usuario cambiando su UID por '0'.
func Rmuser(user string) error {
	// 1. Validar sesión activa y permisos root
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa")
	}
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' puede eliminar usuarios")
	}
	if user == "" {
		return fmt.Errorf("error: el nombre de usuario es obligatorio")
	}

	// 2. Recuperar partición de la RAM
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	// 3. Abrir disco binario
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	// 4. Leer Superbloque e Inodo de users.txt (Inodo 1)
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.Start), 0)
	binary.Read(file, binary.BigEndian, &sb)

	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)
	file.Seek(int64(posInodo1), 0)
	binary.Read(file, binary.BigEndian, &inodeUsers)

	// 5. Leer bloque de datos (Bloque 1)
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock
	file.Seek(int64(posBloqueDatos), 0)
	binary.Read(file, binary.BigEndian, &fileBlock)

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	// 6. Buscar al usuario y cambiar su UID a '0'
	lineas := strings.Split(contenidoRaw, "\n")
	usuarioModificado := false
	var nuevasLineas []string

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 4 && campos[1] == "U" {
			// Si coincide el nombre de usuario y no está ya eliminado (ID != "0")
			if campos[3] == user && campos[0] != "0" {
				campos[0] = "0" // Cambiar UID a 0 (Baja lógica)
				usuarioModificado = true
			}
		}
		nuevasLineas = append(nuevasLineas, strings.Join(campos, ","))
	}

	if !usuarioModificado {
		return fmt.Errorf("error: el usuario '%s' no existe o ya fue eliminado", user)
	}

	// 7. Reescribir el bloque de datos y actualizar metadatos del inodo
	nuevoContenidoStr := strings.Join(nuevasLineas, "\n") + "\n"

	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	binary.Write(file, binary.BigEndian, nuevoBloque)

	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Usuario '%s' eliminado (baja lógica) de forma exitosa!\n", user)
	return nil
}