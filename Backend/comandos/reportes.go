package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	
	"proyecto1/Backend/estructuras"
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

	case "sb":
		return reporteSuperbloque(path, id)

	case "bm_inode":
		return reporteBitmap(path, id, true)

	case "bm_block":
		return reporteBitmap(path, id, false)

	case "disk": 
		return reporteDisk(path, id)
		
	case "tree":  
		return reporteTree(path, id)

	default:
		return fmt.Errorf("error: el reporte '%s' no está implementado o no es válido", name)
	}
}

// reporteMBR lee el disco asociado al ID montado y genera el gráfico del MBR
func reporteMBR(outputPath string, id string) error {
	
	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}
	
	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco para el reporte: %v", err)
	}
	defer file.Close()

	
	var mbr estructuras.MBR
	file.Seek(0, 0)
	if err := binary.Read(file, binary.BigEndian, &mbr); err != nil {
		return fmt.Errorf("error al leer el MBR: %v", err)
	}

	
	var dotBuilder strings.Builder
	dotBuilder.WriteString("digraph G {\n")
	dotBuilder.WriteString("  tbl [\n")
	dotBuilder.WriteString("    shape=plaintext\n")
	dotBuilder.WriteString("    label=<\n")
	dotBuilder.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='5' bgcolor='#F2F4F4'>\n")
	
	// Cabecera reporte
	dotBuilder.WriteString("        <tr><td colspan='2' bgcolor='#1F618D'><font color='white'><b>REPORTE DE MBR</b></font></td></tr>\n")
	
	// fecha
	fechaDisco := strings.TrimRight(string(mbr.Mbr_fecha_creacion[:]), "\x00")
	
	// INfo
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Tamaño</b></td><td>%d bytes</td></tr>\n", mbr.Mbr_tamano))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Fecha_Creación</b></td><td>%s</td></tr>\n", fechaDisco))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Mbr_Disk_Signature</b></td><td>%d</td></tr>\n", mbr.Mbr_dsk_signature))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>Disk_Fit</b></td><td>%c</td></tr>\n", mbr.Dsk_fit))

	//  
	for i, part := range mbr.Mbr_partitions {
		
		nombreLimpio := strings.TrimRight(string(part.Part_name[:]), "\x00")
		

		if part.Part_status == '0' {
			dotBuilder.WriteString(fmt.Sprintf("        <tr><td colspan='2' bgcolor='#E5E7E9'><i>Partición %d: No asignada / Libre</i></td></tr>\n", i+1))
			continue
		}

		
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

	
	dotPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".dot"
	err = os.WriteFile(dotPath, []byte(dotBuilder.String()), 0644)
	if err != nil {
		return fmt.Errorf("error al escribir el archivo .dot intermedio: %v", err)
	}

	GenerarReporteImagen(dotPath, outputPath)

	return nil
}

func reporteDisk(outputPath string, id string) error {
	return reporteMBR(outputPath, id)
}

func reporteSuperbloque(outputPath string, id string) error {
	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	
	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco para el reporte SB: %v", err)
	}
	defer file.Close()


	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque para el reporte: %v", err)
	}

	
	var dotBuilder strings.Builder
	dotBuilder.WriteString("digraph G {\n")
	dotBuilder.WriteString("  tbl [\n")
	dotBuilder.WriteString("    shape=plaintext\n")
	dotBuilder.WriteString("    label=<\n")
	dotBuilder.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='5' bgcolor='#FDFEFE'>\n")
	
	// Encabezado
	dotBuilder.WriteString("        <tr><td colspan='2' bgcolor='#0E6251'><font color='white'><b>REPORTE DE SUPERBLOQUE</b></font></td></tr>\n")
	
	// facha
	fechaMtime := time.Unix(sb.S_mtime, 0).Format("02/01/2006 15:04:05")
	fechaUmtime := "N/A (No desmontado)"
	if sb.S_umtime != 0 {
		fechaUmtime = time.Unix(sb.S_umtime, 0).Format("02/01/2006 15:04:05")
	}

	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_filesystem_type</b></td><td>%d (EXT2)</td></tr>\n", sb.S_filesystem_type))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_inodes_count</b></td><td>%d</td></tr>\n", sb.S_inodes_count))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_blocks_count</b></td><td>%d</td></tr>\n", sb.S_blocks_count))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_free_blocks_count</b></td><td>%d</td></tr>\n", sb.S_free_blocks_count))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_free_inodes_count</b></td><td>%d</td></tr>\n", sb.S_free_inodes_count))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_mtime</b></td><td>%s</td></tr>\n", fechaMtime))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_umtime</b></td><td>%s</td></tr>\n", fechaUmtime))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_mnt_count</b></td><td>%d</td></tr>\n", sb.S_mnt_count))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_magic</b></td><td>0x%X</td></tr>\n", sb.S_magic))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_inode_size</b></td><td>%d bytes</td></tr>\n", sb.S_inode_s))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_block_size</b></td><td>%d bytes</td></tr>\n", sb.S_block_s))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_first_ino</b></td><td>Índice %d</td></tr>\n", sb.S_firts_ino))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_first_blo</b></td><td>Índice %d</td></tr>\n", sb.S_first_blo))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_bm_inode_start</b></td><td>Byte %d</td></tr>\n", sb.S_bm_inode_start))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_bm_block_start</b></td><td>Byte %d</td></tr>\n", sb.S_bm_block_start))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_inode_start</b></td><td>Byte %d</td></tr>\n", sb.S_inode_start))
	dotBuilder.WriteString(fmt.Sprintf("        <tr><td><b>s_block_start</b></td><td>Byte %d</td></tr>\n", sb.S_block_start))

	dotBuilder.WriteString("      </table>\n")
	dotBuilder.WriteString("    >\n")
	dotBuilder.WriteString("  ];\n")
	dotBuilder.WriteString("}\n")
	

	dotPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".dot"
	err = os.WriteFile(dotPath, []byte(dotBuilder.String()), 0644)
	if err != nil {
		return fmt.Errorf("error al escribir archivo .dot del superbloque: %v", err)
	}

	GenerarReporteImagen(dotPath, outputPath)

	
	extension := strings.TrimPrefix(filepath.Ext(outputPath), ".")
	cmd := exec.Command("dot", "-T"+extension, dotPath, "-o", outputPath)
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al compilar el reporte del superbloque con Graphviz: %v", err)
	}

	fmt.Printf("¡Reporte de Superbloque generado con éxito en: '%s'!\n", outputPath)
	return nil
}

func reporteBitmap(outputPath string, id string, esInode bool) error {
	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	var startByte int32
	var cantidad int32
	var titulo string

	if esInode {
		startByte = sb.S_bm_inode_start
		cantidad = sb.S_inodes_count
		titulo = "BITMAP DE INODOS"
	} else {
		startByte = sb.S_bm_block_start
		cantidad = sb.S_blocks_count
		titulo = "BITMAP DE BLOQUES"
	}

	
	bitmapBytes := make([]byte, cantidad)
	file.Seek(int64(startByte), 0)
	if err := binary.Read(file, binary.BigEndian, &bitmapBytes); err != nil {
		return fmt.Errorf("error al leer los bytes del bitmap: %v", err)
	}

	
	var txtBuilder strings.Builder
	txtBuilder.WriteString(fmt.Sprintf("=== REPORTE DE %s ===\n\n", titulo))

	for i := int32(0); i < cantidad; i++ {
		txtBuilder.WriteString(fmt.Sprintf("%c ", bitmapBytes[i]))
		
		
		if (i+1)%20 == 0 {
			txtBuilder.WriteString("\n")
		}
	}
	txtBuilder.WriteString("\n")

	
	err = os.WriteFile(outputPath, []byte(txtBuilder.String()), 0644)
	if err != nil {
		return fmt.Errorf("error al guardar el archivo de reporte del bitmap: %v", err)
	}

	fmt.Printf("¡Reporte de %s generado con éxito en: '%s'!\n", titulo, outputPath)
	return nil
}

// reporteTree  
func reporteTree(outputPath string, id string) error {

	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	
	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco para reporte Tree: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer superbloque: %v", err)
	}

	
	var dotBuilder strings.Builder
	dotBuilder.WriteString("digraph G {\n")
	dotBuilder.WriteString("  rankdir=LR;\n") // Orientación Izquierda a Derecha
	dotBuilder.WriteString("  node [shape=plaintext];\n")

	// Iniciar recorrido recursivo desde el inodo raíz (0)
	err = graficarInodoNodo(file, &sb, 0, &dotBuilder)
	if err != nil {
		return err
	}

	dotBuilder.WriteString("}\n")

	
	dotPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".dot"
	if err := os.WriteFile(dotPath, []byte(dotBuilder.String()), 0644); err != nil {
		return fmt.Errorf("error al escribir archivo .dot de tree: %v", err)
	}

	GenerarReporteImagen(dotPath, outputPath)

	// Compilacion imagen con Graphviz usando 'dot'
	extension := strings.TrimPrefix(filepath.Ext(outputPath), ".")
	cmd := exec.Command("dot", "-T"+extension, dotPath, "-o", outputPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al compilar el reporte TREE con Graphviz: %v", err)
	}

	fmt.Printf("¡Reporte de Árbol Completo (TREE) generado con éxito en: '%s'!\n", outputPath)
	return nil
}


func graficarInodoNodo(file *os.File, sb *estructuras.Superblock, inodoIdx int32, dot *strings.Builder) error {
	
	var inode estructuras.Inode
	posInodo := sb.S_inode_start + (inodoIdx * sb.S_inode_s)
	file.Seek(int64(posInodo), 0)
	binary.Read(file, binary.BigEndian, &inode)

	
	bgColor := "#1F618D" // Azul -> carpetas
	if inode.I_type == '1' {
		bgColor = "#7E5109" // Café -> archivos regulares
	}

	// Tabla HTML 
	dot.WriteString(fmt.Sprintf("  inodo_%d [\n", inodoIdx))
	dot.WriteString("    label=<\n")
	dot.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='4'>\n")
	dot.WriteString(fmt.Sprintf("        <tr><td colspan='2' bgcolor='%s'><font color='white'><b>Inodo %d</b></font></td></tr>\n", bgColor, inodoIdx))
	dot.WriteString(fmt.Sprintf("        <tr><td>i_size</td><td>%d</td></tr>\n", inode.I_s))
	dot.WriteString(fmt.Sprintf("        <tr><td>i_type</td><td>%c</td></tr>\n", inode.I_type))
	
	
	for idx, blkNum := range inode.I_block[:12] {
		if blkNum == -1 {
			dot.WriteString(fmt.Sprintf("        <tr><td>i_block[%d]</td><td>-1</td></tr>\n", idx))
		} else {
			
			dot.WriteString(fmt.Sprintf("        <tr><td>i_block[%d]</td><td port='p_%d'>%d</td></tr>\n", idx, idx, blkNum))
		}
	}
	dot.WriteString("      </table>\n")
	dot.WriteString("    >\n")
	dot.WriteString("  ];\n")

	
	for idx, blkNum := range inode.I_block[:12] {
		if blkNum == -1 {
			continue
		}

		
		dot.WriteString(fmt.Sprintf("  inodo_%d:p_%d -> bloque_%d;\n", inodoIdx, idx, blkNum))

		if inode.I_type == '0' {
			// SI ES CARPETA: Leer el FolderBlock
			var folder estructuras.FolderBlock
			posBloque := sb.S_block_start + (blkNum * sb.S_block_s)
			file.Seek(int64(posBloque), 0)
			binary.Read(file, binary.BigEndian, &folder)

			
			dot.WriteString(fmt.Sprintf("  bloque_%d [\n", blkNum))
			dot.WriteString("    label=<\n")
			dot.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='4' bgcolor='#E8F8F5'>\n")
			dot.WriteString(fmt.Sprintf("        <tr><td colspan='2' bgcolor='#117A65'><font color='white'><b>Bloque Carpeta %d</b></font></td></tr>\n", blkNum))
			
			for bIdx, entrada := range folder.B_content {
				nombre := strings.TrimRight(string(entrada.B_name[:]), "\x00")
				if entrada.B_inodo == -1 {
					dot.WriteString("        <tr><td>-</td><td>-1</td></tr>\n")
				} else {
					dot.WriteString(fmt.Sprintf("        <tr><td>%s</td><td port='b_%d'>%d</td></tr>\n", nombre, bIdx, entrada.B_inodo))
				}
			}
			dot.WriteString("      </table>\n")
			dot.WriteString("    >\n")
			dot.WriteString("  ];\n")

			
			for bIdx, entrada := range folder.B_content {
				nombre := strings.TrimRight(string(entrada.B_name[:]), "\x00")
				if entrada.B_inodo != -1 && nombre != "." && nombre != ".." {
					
					dot.WriteString(fmt.Sprintf("  bloque_%d:b_%d -> inodo_%d;\n", blkNum, bIdx, entrada.B_inodo))
					
					
					err := graficarInodoNodo(file, sb, entrada.B_inodo, dot)
					if err != nil {
						return err
					}
				}
			}

		} else if inode.I_type == '1' {
			// SI ES ARCHIVO: Leer el FileBlock plano
			var fileBlk estructuras.FileBlock
			posBloque := sb.S_block_start + (blkNum * sb.S_block_s)
			file.Seek(int64(posBloque), 0)
			binary.Read(file, binary.BigEndian, &fileBlk)

			contenidoLimpio := strings.TrimRight(string(fileBlk.B_content[:]), "\x00")
			
			contenidoLimpio = strings.ReplaceAll(contenidoLimpio, "<", "&lt;")
			contenidoLimpio = strings.ReplaceAll(contenidoLimpio, ">", "&gt;")

			// Graficar la tabla del bloque de contenido de texto
			dot.WriteString(fmt.Sprintf("  bloque_%d [\n", blkNum))
			dot.WriteString("    label=<\n")
			dot.WriteString("      <table border='0' cellborder='1' cellspacing='0' cellpadding='4' bgcolor='#FEF9E7'>\n")
			dot.WriteString(fmt.Sprintf("        <tr><td bgcolor='#B7950B'><font color='white'><b>Bloque Archivo %d</b></font></td></tr>\n", blkNum))
			dot.WriteString(fmt.Sprintf("        <tr><td><font face='monospace'>%s</font></td></tr>\n", contenidoLimpio))
			dot.WriteString("      </table>\n")
			dot.WriteString("    >\n")
			dot.WriteString("  ];\n")
		}
	}
	return nil
}

func GenerarReporteImagen(dotPath string, outputPath string) {
	
	ext := "png"  
	if strings.Contains(outputPath, ".") {
		parts := strings.Split(outputPath, ".")
		ext = parts[len(parts)-1] 
	}

	
	flagExtension := "-T" + ext
	cmd := exec.Command("dot", flagExtension, dotPath, "-o", outputPath)

	
	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error de Graphviz al generar el reporte (%s): %v\n", outputPath, err)
		return
	}

	fmt.Printf("¡Reporte '%s' generado con éxito!\n", outputPath)
}