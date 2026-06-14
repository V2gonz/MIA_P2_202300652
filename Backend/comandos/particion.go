package comandos

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"

	"proyecto1/reportes"  
)

// Estructura auxiliar para manejar los espacios libres (gaps) entre particiones
type Gap struct {
	Start int32
	End   int32
	Size  int32
}

func Fdisk(size int32, unit string, path string, partType string, fit string, name string) error {
	if size <= 0 {
		return fmt.Errorf("error: el tamaño (-size) debe ser mayor a 0")
	}
	if name == "" {
		return fmt.Errorf("error: el nombre (-name) es obligatorio")
	}

	// K
	unit = strings.ToUpper(unit)
	if unit == "" {
		unit = "K"
	}
	var sizeInBytes int32
	switch unit {
	case "B":
		sizeInBytes = size
	case "K":
		sizeInBytes = size * 1024
	case "M":
		sizeInBytes = size * 1024 * 1024
	default:
		return fmt.Errorf("error: unidad (-unit) no válida. Use B, K o M")
	}

	// P
	partType = strings.ToUpper(partType)
	if partType == "" {
		partType = "P"
	}
	if partType != "P" && partType != "E" && partType != "L" {
		return fmt.Errorf("error: tipo de partición (-type) no válido. Use P, E o L")
	}

	// WF
	fit = strings.ToUpper(fit)
	if fit == "" {
		fit = "WF"
	}
	if fit != "BF" && fit != "FF" && fit != "WF" {
		return fmt.Errorf("error: ajuste (-fit) no válido. Use BF, FF o WF")
	}

	// Lectura/escritura 
	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error: el disco en '%s' no existe o no se puede abrir", path)
	}
	defer file.Close()

	// Leer MBR  
	var mbr estructuras.MBR
	mbrSize := int32(binary.Size(mbr))
	
	file.Seek(0, 0)
	mbrBytes := make([]byte, mbrSize)
	if _, err := file.Read(mbrBytes); err != nil {
		return fmt.Errorf("error al leer el MBR: %v", err)
	}

	buffer := bytes.NewBuffer(mbrBytes)
	if err := binary.Read(buffer, binary.BigEndian, &mbr); err != nil {
		return fmt.Errorf("error al deserializar el MBR: %v", err)
	}

	// Validaciones restricciones
	countParticiones := 0
	hasExtended := false
	var nameBytes [16]byte
	copy(nameBytes[:], []byte(name))

	for _, p := range mbr.Mbr_partitions {
		if p.Part_status != '0' {  
			countParticiones++
			if p.Part_type == 'E' {
				hasExtended = true
			}
			
			if p.Part_name == nameBytes {
				return fmt.Errorf("error: ya existe una partición con el nombre '%s' en este disco", name)
			}
		}
	}

	if partType == "L" {
		return fmt.Errorf("por ahora estamos manejando particiones primarias y extendidas. Lógicas se implementarán en la sección de EBR")
	}

	
	if countParticiones >= 4 {
		return fmt.Errorf("error: ya se alcanzó el límite máximo de 4 particiones en el disco")
	}

	
	if partType == "E" && hasExtended {
		return fmt.Errorf("error: ya existe una partición extendida en el disco. Solo se permite una")
	}

	// Detección de fragmentos/gaps libres
	var activas []estructuras.Partition
	for _, p := range mbr.Mbr_partitions {
		if p.Part_status != '0' {
			activas = append(activas, p)
		}
	}
	sort.Slice(activas, func(i, j int) bool {
		return activas[i].Part_start < activas[j].Part_start
	})

	// Identificar todos los Gaps (espacios libres) en el disco
	var gaps []Gap
	currentStart := mbrSize 

	for _, p := range activas {
		if p.Part_start > currentStart {
			gaps = append(gaps, Gap{
				Start: currentStart,
				End:   p.Part_start,
				Size:  p.Part_start - currentStart,
			})
		}
		currentStart = p.Part_start + p.Part_s
	}

	if mbr.Mbr_tamano > currentStart {
		gaps = append(gaps, Gap{
			Start: currentStart,
			End:   mbr.Mbr_tamano,
			Size:  mbr.Mbr_tamano - currentStart,
		})
	}

	// Filtrar gasps donde si cabe 
	var gapsValidos []Gap
	for _, g := range gaps {
		if g.Size >= sizeInBytes {
			gapsValidos = append(gapsValidos)
			gapsValidos = append(gapsValidos, g)
		}
	}

	if len(gapsValidos) == 0 {
		return fmt.Errorf("error: no hay suficiente espacio contiguo en el disco para una partición de %d bytes", sizeInBytes)
	}

	// Seleccionar el gap adecuado según el tipo de ajuste 
	var gapSeleccionado Gap
	switch fit {
	case "FF":  
		gapSeleccionado = gapsValidos[0]

	case "BF":  
		gapSeleccionado = gapsValidos[0]
		for _, g := range gapsValidos {
			if g.Size < gapSeleccionado.Size {
				gapSeleccionado = g
			}
		}

	case "WF":  
		gapSeleccionado = gapsValidos[0]
		for _, g := range gapsValidos {
			if g.Size > gapSeleccionado.Size {
				gapSeleccionado = g
			}
		}
	}

	// Buscar un slot vacío en el arreglo del MBR para guardar los datos 
	slotIndex := -1
	for i, p := range mbr.Mbr_partitions {
		if p.Part_status == '0' {
			slotIndex = i
			break
		}
	}

	// COnfiguracion 
	mbr.Mbr_partitions[slotIndex].Part_status = '1'  
	mbr.Mbr_partitions[slotIndex].Part_type = partType[0]
	mbr.Mbr_partitions[slotIndex].Part_fit = fit[0]
	if fit == "BF" {
		mbr.Mbr_partitions[slotIndex].Part_fit = 'B'
	} else if fit == "WF" {
		mbr.Mbr_partitions[slotIndex].Part_fit = 'W'
	} else {
		mbr.Mbr_partitions[slotIndex].Part_fit = 'F'
	}
	mbr.Mbr_partitions[slotIndex].Part_start = gapSeleccionado.Start
	mbr.Mbr_partitions[slotIndex].Part_s = sizeInBytes
	mbr.Mbr_partitions[slotIndex].Part_name = nameBytes
	mbr.Mbr_partitions[slotIndex].Part_correlative = int32(slotIndex + 1)
	copy(mbr.Mbr_partitions[slotIndex].Part_id[:], []byte("0000"))

	
	if partType == "E" {
		var ebrInicial estructuras.EBR
		ebrInicial.Part_mount = '0'
		ebrInicial.Part_fit = 'W'  
		ebrInicial.Part_start = gapSeleccionado.Start
		ebrInicial.Part_s = 0
		ebrInicial.Part_next = -1
		copy(ebrInicial.Part_name[:], []byte("EMPTY_EBR"))

		file.Seek(int64(gapSeleccionado.Start), 0)
		var ebrBuf bytes.Buffer
		binary.Write(&ebrBuf, binary.BigEndian, ebrInicial)
		file.Write(ebrBuf.Bytes())
	}

	// Escribir de vuelta el MBR modificado al inicio del archivo 
	file.Seek(0, 0)
	var outBuf bytes.Buffer
	if err := binary.Write(&outBuf, binary.BigEndian, mbr); err != nil {
		return fmt.Errorf("error al serializar el MBR actualizado: %v", err)
	}

	if _, err := file.Write(outBuf.Bytes()); err != nil {
		return fmt.Errorf("error al guardar el MBR en el disco: %v", err)
	}

	fmt.Printf("¡Partición '%s' (%s) creada con éxito!\nInicio: byte %d | Tamaño: %d bytes | Ajuste: %s\n", 
		name, partType, gapSeleccionado.Start, sizeInBytes, fit)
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