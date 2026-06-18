package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"proyecto1/reportes"  
)

// RepMain es la función que administra el switch de qué reporte generar
func RepMain(name string, path string, id string) error {
	name = strings.ToLower(name)
	if name == "" || path == "" || id == "" {
		return fmt.Errorf("error: los parámetros -name, -path y -id son obligatorios para el comando REP")
	}

	// Asegurar que las carpetas de la ruta destino existan
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error al crear los directorios para el reporte: %v", err)
	}

	// Derivar según el tipo de reporte solicitado
	switch name {
	case "mbr":
		return reporteMBR(path, id)
	default:
		return fmt.Errorf("error: el reporte '%s' no está implementado o no es válido", name)
	}
}

// reporteMBR lee el disco asociado al ID montado y genera el gráfico del MBR
func reporteMBR(outputPath string, id string) error {
	// 1. Obtener la partición montada en RAM para saber la ruta del disco (.dsk)
	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	// 2. Abrir el disco físico en modo lectura
	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco para el reporte: %v", err)
	}
	defer file.Close()

	// 3. Leer el MBR físico desde el byte 0
	var mbr estructuras.MBR
	file.Seek(0, 0)
	if err := binary.Read(file, binary.BigEndian, &mbr); err != nil {
		return fmt.Errorf("error al leer el MBR: %v", err)
	}

	// 4. Iniciar la construcción del string en formato DOT de Graphviz usando tablas HTML
	var dotBuilder strings.Builder
	dotBuilder.WriteString("digraph G {\n")
	dotBuilder.WriteString("  tbl [\n")
	dotBuilder.WriteString("    shape=plaintext\n")
	dotBuilder.WriteString("    label=<\n")
	dotBuilder.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='5' bgcolor='#F2F4F4'>\n")
	
	// Cabecera principal del reporte
	dotBuilder.WriteString("        <tr><td colspan='2' bgcolor='#1F618D'><font color='white'><b>REPORTE DE MBR</b></font></td></tr>\n")
	
	// Formatear la fecha de creación del disco a un string legible
	fechaDisco := time.Unix(mbr.Mbr_fecha_creacion, 0).Format("02/01/2006 15:04:05")
	
	// Filas con la información general del disco
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Tamaño</b></td><td>%d bytes</td></tr>\n", mbr.Mbr_tamano))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Fecha_Creación</b></td><td>%s</td></tr>\n", fechaDisco))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Disk_Signature</b></td><td>%d</td></tr>\n", mbr.Mbr_dsk_signature))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Disk_Fit</b></td><td>%c</td></tr>\n", mbr.Disk_fit))

	// 5. Recorrer las 4 particiones del arreglo del MBR
	for i, part := range mbr.Mbr_partitions {
		// Limpiar el nombre de la partición quitando los bytes nulos (\x00)
		nombreLimpio := strings.TrimRight(string(part.Part_name[:]), "\x00")
		
		// Si la partición tiene estatus '0', significa que esa ranura está vacía/disponible
		if part.Part_status == '0' {
			dotBuilder.WriteString(fmt.Sprintf("        <tr><td colspan='2' bgcolor='#E5E7E9'><i>Partición %d: No asignada / Libre</i></td></tr>\n", i+1))
			continue
		}

		// Si está ocupada, imprimimos todos sus metadatos internos en una sección dedicada
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td colspan='2' bgcolor='#34495E'><font color='white'><b>Partición %d (%s)</b></font></td></tr>\n", i+1, nombreLimpio))
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td>Part_status</td><td>%c</td></tr>\n", part.Part_status))
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td>Part_type</td><td>%c</td></tr>\n", part.Part_type))
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td>Part_fit</td><td>%c</td></tr>\n", part.Part_fit))
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td>Part_start</td><td>%d</td></tr>\n", part.Part_start))
		dotBuilder.WriteString(fmt.Sprintf("        <tr><td>Part_size</td><td>%d bytes</td></tr>\n", part.Part_s))
	}

	dotBuilder.WriteString("      </table>\n")
	dotBuilder.WriteString("    >\n")
	dotBuilder.WriteString("  ];\n")
	dotBuilder.WriteString("}\n")

	// 6. Escribir el archivo de texto intermedio con extensión '.dot'
	dotPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".dot"
	err = os.WriteFile(dotPath, []byte(dotBuilder.String()), 0644)
	if err != nil {
		return fmt.Errorf("error al escribir el archivo .dot intermedio: %v", err)
	}

	// 7. Invocar a Graphviz mediante la consola de Linux para generar la imagen física
	// El comando en Linux equivale a: dot -Tpng reporte.dot -o reporte.png
	extension := strings.TrimPrefix(filepath.Ext(outputPath), ".") // Extrae 'png', 'pdf', etc.
	cmd := exec.Command("dot", "-T"+extension, dotPath, "-o", outputPath)
	
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("error al ejecutar Graphviz (¿está instalado 'dot' en el sistema?): %v", err)
	}

	fmt.Printf("¡Reporte MBR generado con éxito en de la imagen: '%s'!\n", outputPath)
	return nil
}