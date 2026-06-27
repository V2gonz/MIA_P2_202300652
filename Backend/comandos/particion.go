package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/Backend/estructuras"
)


type Gap struct {
	Start int32
	End   int32
	Size  int32
}

func Fdisk(size int32, path string, name string, unit string, partitionType string, fit string) error {

	if size <= 0 || path == "" || name == "" {
		return fmt.Errorf("error: parámetros obligatorios inválidos en FDISK")
	}
	partitionType = strings.ToUpper(partitionType)
	unit = strings.ToUpper(unit)
	fit = strings.ToUpper(fit)

	
	var sizeInBytes int32 = size
	if unit == "K" {
		sizeInBytes = size * 1024
	} else if unit == "M" {
		sizeInBytes = size * 1024 * 1024
	}

	
	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	// Leer el MBR
	var mbr estructuras.MBR
	file.Seek(0, 0)
	binary.Read(file, binary.BigEndian, &mbr)

	for _, part := range mbr.Mbr_partitions {
		partName := strings.TrimRight(string(part.Part_name[:]), "\x00")
		if part.Part_status != '0' && partName == name {
			return fmt.Errorf("error: ya existe una partición con el nombre '%s' en el disco", name)
		}
	}

	
	tieneExtendida := false
	var indexExtendida int = -1
	for i, part := range mbr.Mbr_partitions {
		if part.Part_status != '0' && (part.Part_type == 'E' || part.Part_type == 'e') {
			tieneExtendida = true
			indexExtendida = i
			break
		}
	}

	// CASO A: CREACIÓN DE PARTICIONES LÓGICAS (TYPE = L)
	if partitionType == "L" {
		if !tieneExtendida {
			return fmt.Errorf("error: no se puede crear una partición lógica porque no existe una partición extendida en el disco")
		}

		partExt := mbr.Mbr_partitions[indexExtendida]
		
		
		posActualEBR := partExt.Part_start
		var ebrActual estructuras.EBR
		var posUltimoEBR int32 = -1

		for posActualEBR != -1 {
			file.Seek(int64(posActualEBR), 0)
			binary.Read(file, binary.BigEndian, &ebrActual)

			ebrName := strings.TrimRight(string(ebrActual.Part_name[:]), "\x00")
			if ebrActual.Part_status != '0' && ebrName == name {
				return fmt.Errorf("Error: el nombre '%s' ya está siendo usado por otra partición lógica", name)
			}

			posUltimoEBR = posActualEBR
			posActualEBR = ebrActual.Part_next
		}

		
		file.Seek(int64(posUltimoEBR), 0)
		binary.Read(file, binary.BigEndian, &ebrActual)

		var nuevoStart int32
		if ebrActual.Part_status == '0' {
			
			nuevoStart = posUltimoEBR
		} else {
			
			nuevoStart = ebrActual.Part_start + ebrActual.Part_s
		}

		
		if nuevoStart+sizeInBytes > partExt.Part_start+partExt.Part_s {
			return fmt.Errorf("Error: espacio insuficiente dentro de la partición extendida para alojar esta partición lógica")
		}

		// Configurar el nuevo EBR
		var nuevoEBR estructuras.EBR
		nuevoEBR.Part_status = '1' // Ocupado
		nuevoEBR.Part_fit = fit[0]
		nuevoEBR.Part_start = nuevoStart + int32(binary.Size(estructuras.EBR{})) 
		nuevoEBR.Part_s = sizeInBytes
		nuevoEBR.Part_next = -1
		copy(nuevoEBR.Part_name[:], []byte(name))

		if ebrActual.Part_status == '0' {
			
			file.Seek(int64(posUltimoEBR), 0)
			binary.Write(file, binary.BigEndian, nuevoEBR)
		} else {
			
			ebrActual.Part_next = nuevoStart
			file.Seek(int64(posUltimoEBR), 0)
			binary.Write(file, binary.BigEndian, ebrActual)

			file.Seek(int64(nuevoStart), 0)
			binary.Write(file, binary.BigEndian, nuevoEBR)
		}

		fmt.Printf("¡Partición lógica '%s' creada con éxito dentro de la extendida!\n", name)
		return nil
	}

	
	// CASO B: CREACIÓN DE PARTICIONES PRIMARIAS (P) O EXTENDIDAS (E)
	if partitionType == "E" && tieneExtendida {
		return fmt.Errorf("error: el disco ya posee una partición extendida, no se permite crear otra")
	}

	
	ranuraLibre := -1
	var startByte int32 = int32(binary.Size(estructuras.MBR{}))

	for i, part := range mbr.Mbr_partitions {
		if part.Part_status == '0' {
			ranuraLibre = i
			break
		} else {
			startByte = part.Part_start + part.Part_s
		}
	}

	if ranuraLibre == -1 {
		return fmt.Errorf("error: el disco ya tiene ocupadas sus 4 particiones primarias/extendidas máximas")
	}

	if startByte+sizeInBytes > mbr.Mbr_tamano {
		return fmt.Errorf("error: no hay suficiente espacio contiguo libre al final del disco para esta partición")
	}

	
	mbr.Mbr_partitions[ranuraLibre].Part_status = '1'
	mbr.Mbr_partitions[ranuraLibre].Part_type = partitionType[0]
	mbr.Mbr_partitions[ranuraLibre].Part_fit = fit[0]
	mbr.Mbr_partitions[ranuraLibre].Part_start = startByte
	mbr.Mbr_partitions[ranuraLibre].Part_s = sizeInBytes
	copy(mbr.Mbr_partitions[ranuraLibre].Part_name[:], []byte(name))

	
	if partitionType == "E" {
		var ebrInicial estructuras.EBR
		ebrInicial.Part_status = '0' 
		ebrInicial.Part_next = -1
		ebrInicial.Part_start = startByte
		ebrInicial.Part_s = 0

		file.Seek(int64(startByte), 0)
		binary.Write(file, binary.BigEndian, ebrInicial)
	}

	
	file.Seek(0, 0)
	binary.Write(file, binary.BigEndian, &mbr)

	fmt.Printf("¡Partición %s '%s' creada con éxito de %d bytes!\n", partitionType, name, sizeInBytes)
	return nil
}


/////// Manejo en Memoria RAM  

// ParticionMontada  
type ParticionMontada struct {
	ID        string  
	Path      string  
	PartName  string 
	PartStart int32   
	PartSize  int32   
}

// DiscoMontado 
type DiscoMontado struct {
	Path       string
	NumDisco   int     
	LetraIndex int     
}


var ListaMontajes []ParticionMontada
var DiscosMapeados []DiscoMontado
var ContadorDiscos = 1


const UltimosDigitosCarnet = "52" 


func Mount(path string, name string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error: el disco en '%s' no existe", path)
	}
	defer file.Close()

	
	var mbr estructuras.MBR
	file.Seek(0, 0)
	if err := binary.Read(file, binary.BigEndian, &mbr); err != nil {
		return fmt.Errorf("error al leer el MBR: %v", err)
	}

	// Buscar partición en el MBR
	var nameBytes [16]byte
	copy(nameBytes[:], []byte(name))
	slotIndex := -1

	for i, p := range mbr.Mbr_partitions {
		if p.Part_status != '0' && p.Part_name == nameBytes {
			slotIndex = i
			break
		}
	}

	if slotIndex == -1 {
		return fmt.Errorf("error: no se encontró la partición '%s' en el disco", name)
	}

	particionTarget := mbr.Mbr_partitions[slotIndex]

	// Verificacion 
	for _, m := range ListaMontajes {
		if m.Path == path && m.PartName == name {
			return fmt.Errorf("error: la partición '%s' ya se encuentra montada con el ID %s", name, m.ID)
		}
	}

	var numDiscoAsignado int
	var letraAsignada byte
	discoEncontradoIndex := -1

	for i, d := range DiscosMapeados {
		if d.Path == path {
			discoEncontradoIndex = i
			break
		}
	}

	if discoEncontradoIndex != -1 {
		
		numDiscoAsignado = DiscosMapeados[discoEncontradoIndex].NumDisco
		letraAsignada = byte('A' + DiscosMapeados[discoEncontradoIndex].LetraIndex)
		DiscosMapeados[discoEncontradoIndex].LetraIndex++
	} else {
		
		numDiscoAsignado = ContadorDiscos
		ContadorDiscos++
		letraAsignada = 'A'

		nuevoDisco := DiscoMontado{
			Path:       path,
			NumDisco:   numDiscoAsignado,
			LetraIndex: 1,  
		}
		DiscosMapeados = append(DiscosMapeados, nuevoDisco)
	}

	generatedID := fmt.Sprintf("%s%d%c", UltimosDigitosCarnet, numDiscoAsignado, letraAsignada)

	//Guardar en lista global  
	nuevaMontada := ParticionMontada{
		ID:        generatedID,
		Path:      path,
		PartName:  name,
		PartStart: particionTarget.Part_start,
		PartSize:  particionTarget.Part_s,
	}
	ListaMontajes = append(ListaMontajes, nuevaMontada)

	
	fmt.Printf("¡Partición montada con éxito!\n")
	MostrarMontajes()

	return nil
}

func MostrarMontajes() {
	fmt.Println("--- PARTICIONES MONTADAS ACTUALMENTE ---")
	if len(ListaMontajes) == 0 {
		fmt.Println("(Ninguna partición montada)")
		return
	}
	for _, m := range ListaMontajes {
		fmt.Printf("ID: %s | Disco: %s | Partición: %s | Inicio: %d\n", m.ID, m.Path, m.PartName, m.PartStart)
	}
	fmt.Println("----------------------------------------")
}

func GetMount(id string) (ParticionMontada, error) {
	for _, m := range ListaMontajes {
		if m.ID == id {
			return m, nil
		}
	}
	return ParticionMontada{}, fmt.Errorf("error: no hay ninguna partición montada con el ID '%s'", id)
}

func Unmount(id string) {
	
	if id == "" {
		fmt.Println("error: El parámetro -id es obligatorio en unmount.")
		return
	}
	
	encontrado := false
	for i, part := range ListaMontajes {
		if part.ID == id {
			
			ListaMontajes = append(ListaMontajes[:i], ListaMontajes[i+1:]...)
			
			fmt.Printf("¡Partición con ID '%s' desmontada exitosamente!\n", id)
			encontrado = true
			break
		}
	}

	
	if !encontrado {
		fmt.Printf("error: No se encontró ninguna partición montada con el ID '%s'.\n", id)
	}
}