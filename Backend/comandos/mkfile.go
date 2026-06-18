package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"

	"proyecto1/reportes"  
)

// Mkfile es el comando principal encargado de crear archivos en el sistema EXT2
func Mkfile(path string, r bool, size int32, cont string) error {
	// 1. Validar sesión activa
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa en el sistema")
	}

	if path == "" {
		return fmt.Errorf("error: el parámetro -path es obligatorio")
	}

	if size < 0 {
		return fmt.Errorf("error: el parámetro -size no puede ser negativo")
	}

	// 2. Recuperar la partición montada en RAM
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	// 3. Abrir el archivo de disco simulado
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	// 4. Leer el Superbloque
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.Start), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	// 5. Separar la ruta para aislar las carpetas del nombre del archivo
	// Ej: /home/user/docs/tareas.txt -> Carpetas: ["home", "user", "docs"] | Archivo: "tareas.txt"
	partes := strings.Split(path, "/")
	var carpetas []string
	var nombreArchivo string

	for _, p := range partes {
		p = strings.TrimSpace(p)
		if p != "" {
			carpetas = append(carpetas, p)
		}
	}

	if len(carpetas) == 0 {
		return fmt.Errorf("error: la ruta del archivo no es válida")
	}

	nombreArchivo = carpetas[len(carpetas)-1] // El último elemento es el archivo
	carpetas = carpetas[:len(carpetas)-1]    // Dejamos solo los directorios padres

	// 6. Navegar o crear recursivamente los directorios padres usando el Inodo Raíz (0)
	var inodoActual int32 = 0

	for _, nombreCarpeta := range carpetas {
		siguienteInodo, encontrado := buscarEnCarpeta(file, &sb, inodoActual, nombreCarpeta)

		if encontrado {
			inodoActual = siguienteInodo
		} else {
			// Si no existe el padre y no es recursivo, se cancela la operación
			if !r {
				return fmt.Errorf("error: el directorio '%s' no existe en la ruta y no se activó el parámetro -r", nombreCarpeta)
			}

			// Crear la carpeta faltante en el disco
			nuevoInodo, err := crearDirectorioFisico(file, &sb, inodoActual, nombreCarpeta)
			if err != nil {
				return err
			}
			inodoActual = nuevoInodo
		}
	}

	// 7. Verificar si el archivo ya existe dentro de la carpeta contenedora final
	_, yaExiste := buscarEnCarpeta(file, &sb, inodoActual, nombreArchivo)
	if yaExiste {
		return fmt.Errorf("error: el archivo o directorio '%s' ya existe en esa ubicación", nombreArchivo)
	}

	// 8. Preparar el contenido del archivo según los parámetros size o cont
	var contenidoFinal []byte
	if size > 0 {
		// Generar caracteres numéricos secuenciales "0123456789012345..."
		contenidoFinal = make([]byte, size)
		for i := int32(0); i < size; i++ {
			contenidoFinal[i] = byte('0' + (i % 10))
		}
	} else if cont != "" {
		contenidoFinal = []byte(cont)
	} else {
		contenidoFinal = []byte("") // Archivo vacío
	}

	// 9. Crear físicamente el archivo en el disco
	err = crearArchivoFisico(file, &sb, inodoActual, nombreArchivo, contenidoFinal)
	if err != nil {
		return err
	}

	// 10. Guardar el estado actualizado del Superbloque
	file.Seek(int64(particionRAM.Start), 0)
	binary.Write(file, binary.BigEndian, sb)

	fmt.Printf("¡Archivo '%s' creado con éxito en la ruta '%s'!\n Tamaño: %d bytes.\n", nombreArchivo, path, len(contenidoFinal))
	return nil
}

// Función encargada de reservar inodos y bloques físicos de texto para asentar el archivo
func crearArchivoFisico(file *os.File, sb *estructuras.Superblock, inodoPadre int32, nombreArchivo string, contenido []byte) error {
	// 1. Calcular cuántos bloques de 64 bytes necesitamos para el contenido del archivo
	sizeContenido := int32(len(contenido))
	var numBloquesNecesarios int32 = sizeContenido / 64
	if sizeContenido%64 != 0 || sizeContenido == 0 {
		numBloquesNecesarios++
	}

	// Restricción del enunciado simple: No superar los 12 bloques directos por simplicidad inicial
	if numBloquesNecesarios > 12 {
		return fmt.Errorf("error: el contenido del archivo excede la capacidad máxima de direccionamiento directo (12 bloques = 768 bytes)")
	}

	// 2. Encontrar un inodo libre para el archivo
	nuevoInodoIdx := encontrarLibreBitmap(file, sb.S_bm_inode_start, sb.S_inodes_count)
	if nuevoInodoIdx == -1 {
		return fmt.Errorf("error: no hay inodos disponibles en la partición")
	}

	// 3. Encontrar y reservar los bloques necesarios en el bitmap de bloques
	var bloquesAsignados []int32
	for i := int32(0); i < numBloquesNecesarios; i++ {
		bloqueLibre := encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)
		if bloqueLibre == -1 {
			return fmt.Errorf("error: no hay suficientes bloques disponibles en la partición")
		}
		// Marcarlo temporalmente como ocupado para que el bucle no agarre el mismo
		marcarOcupadoBitmap(file, sb.S_bm_block_start, bloqueLibre)
		bloquesAsignados = append(bloquesAsignados, bloqueLibre)
		sb.S_free_blocks_count--
	}

	// 4. Registrar la entrada del archivo dentro del inodo de la carpeta padre
	var inodePadre estructuras.Inode
	posInodoPadre := sb.S_inode_start + (inodoPadre * sb.S_inode_s)
	file.Seek(int64(posInodoPadre), 0)
	binary.Read(file, binary.BigEndian, &inodePadre)

	entradaRegistrada := false

	for i, numBloque := range inodePadre.I_block {
		if numBloque == -1 {
			// Si el bloque del padre está vacío, creamos un nuevo bloque de carpeta para él
			bloqueNuevoPadre := encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)
			if bloqueNuevoPadre == -1 {
				return fmt.Errorf("error: espacio insuficiente")
			}
			marcarOcupadoBitmap(file, sb.S_bm_block_start, bloqueNuevoPadre)
			sb.S_free_blocks_count--

			var nuevoFolderBlockPadre estructuras.FolderBlock
			for j := 0; j < 4; j++ {
				nuevoFolderBlockPadre.B_content[j].B_inodo = -1
			}
			copy(nuevoFolderBlockPadre.B_content[0].B_name[:], []byte(nombreArchivo))
			nuevoFolderBlockPadre.B_content[0].B_inodo = nuevoInodoIdx

			file.Seek(int64(sb.S_block_start+(bloqueNuevoPadre*sb.S_block_s)), 0)
			binary.Write(file, binary.BigEndian, nuevoFolderBlockPadre)

			inodePadre.I_block[i] = bloqueNuevoPadre
			entradaRegistrada = true
			break
		}

		// Si el bloque ya existe, buscamos una ranura libre de las 4 disponibles
		posBloque := sb.S_block_start + (numBloque * sb.S_block_s)
		file.Seek(int64(posBloque), 0)
		var folderBlock estructuras.FolderBlock
		binary.Read(file, binary.BigEndian, &folderBlock)

		for j := 0; j < 4; j++ {
			if folderBlock.B_content[j].B_inodo == -1 {
				copy(folderBlock.B_content[j].B_name[:], []byte(nombreArchivo))
				folderBlock.B_content[j].B_inodo = nuevoInodoIdx

				file.Seek(int64(posBloque), 0)
				binary.Write(file, binary.BigEndian, folderBlock)
				entradaRegistrada = true
				break
			}
		}
		if entradaRegistrada {
			break
		}
	}

	if !entradaRegistrada {
		return fmt.Errorf("error: la carpeta contenedora está llena (límite de entradas alcanzado)")
	}

	// Guardar el inodo modificado de la carpeta padre
	inodePadre.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodoPadre), 0)
	binary.Write(file, binary.BigEndian, inodePadre)

	// 5. Marcar ocupado el bitmap de inodos para el nuevo archivo
	marcarOcupadoBitmap(file, sb.S_bm_inode_start, nuevoInodoIdx)
	sb.S_free_inodes_count--

	// 6. Construir y escribir el Inodo del Archivo
	var nuevoArchivoInode estructuras.Inode
	nuevoArchivoInode.I_uid = LoggedUser.IDUsuario
	nuevoArchivoInode.I_gid = 1
	nuevoArchivoInode.I_s = sizeContenido
	nuevoArchivoInode.I_ctime = time.Now().Unix()
	nuevoArchivoInode.I_atime = time.Now().Unix()
	nuevoArchivoInode.I_mtime = time.Now().Unix()
	nuevoArchivoInode.I_type = '1' // '1' representa un archivo regular
	copy(nuevoArchivoInode.I_perm[:], []byte("664"))

	for k := 0; k < 15; k++ {
		nuevoArchivoInode.I_block[k] = -1
	}

	// Mapear los bloques de datos asignados en los apuntadores directos
	for idx, blkNum := range bloquesAsignados {
		nuevoArchivoInode.I_block[idx] = blkNum
	}

	// Escribir el inodo del archivo en la tabla de inodos
	file.Seek(int64(sb.S_inode_start+(nuevoInodoIdx*sb.S_inode_s)), 0)
	binary.Write(file, binary.BigEndian, nuevoArchivoInode)

	// 7. Escribir los datos fragmentados en bloques de archivo de 64 bytes
	for idx, blkNum := range bloquesAsignados {
		var fileBlock estructuras.FileBlock

		startByteContenido := idx * 64
		endByteContenido := startByteContenido + 64
		if endByteContenido > sizeContenido {
			endByteContenido = sizeContenido
		}

		// Copiar el fragmento correspondiente de bytes al bloque
		fragmento := contenido[startByteContenido:endByteContenido]
		copy(fileBlock.B_content[:], fragmento)

		// Guardar físicamente el bloque de archivo
		file.Seek(int64(sb.S_block_start+(blkNum*sb.S_block_s)), 0)
		binary.Write(file, binary.BigEndian, fileBlock)
	}

	// Actualizar los próximos libres en el superbloque
	sb.S_firts_ino = encontrarLibreBitmap(file, sb.S_bm_inode_start, sb.S_inodes_count)
	sb.S_first_blo = encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)

	return nil
}