import React, { useState } from 'react';
import axios from 'axios';

function IdeConsole() {
  const [script, setScript] = useState('');
  const [consoleOutput, setConsoleOutput] = useState([]);

  const handleExecute = async () => {
    if (!script.trim()) return;

    try {
      const response = await axios.post('http://localhost:8080/api/command', {
        comando: script
      });

      if (response.data.error) {
		setConsoleOutput(prev => [...prev, `❌ Error: ${response.data.error}`]);
      } else {
		setConsoleOutput(prev => [...prev, `>>> ${script}`, response.data.output]);
      }
    } catch (error) {
      setConsoleOutput(prev => [...prev, `❌ Error de conexión con el backend: ${error.message}`]);
    }
  };

  return (
    <div style={{ padding: '20px', fontFamily: 'monospace', backgroundColor: '#1e1e1e', color: '#fff', minHeight: '100vh' }}>
      <h2>GoScript IDE 🚀</h2>
      
      {/* Editor de Código */}
      <textarea
        value={script}
        onChange={(e) => setScript(e.target.value)}
        placeholder="# Escribe tus comandos aquí... e.g. mkdisk -size=3000"
        style={{
          width: '100%',
          height: '200px',
          backgroundColor: '#2d2d2d',
          color: '#a9dc76',
          padding: '10px',
          borderRadius: '5px',
          border: '1px solid #444',
          fontFamily: 'monospace',
          fontSize: '14px'
        }}
      />
      
      <br />
      <button 
        onClick={handleExecute}
        style={{
          marginTop: '10px',
          padding: '10px 20px',
          backgroundColor: '#fc9867',
          border: 'none',
          borderRadius: '4px',
          cursor: 'pointer',
          fontWeight: 'bold'
        }}
      >
        Ejecutar Script
      </button>

      {/* Consola de salida */}
      <h3 style={{ marginTop: '30px', color: '#78dce8' }}>Consola de Salida</h3>
      <div style={{
        backgroundColor: '#000',
        padding: '15px',
        height: '250px',
        overflowY: 'scroll',
        borderRadius: '5px',
        border: '1px solid #333',
        color: '#fcfcfa'
      }}>
        {consoleOutput.map((line, index) => (
          <div key={index} style={{ marginBottom: '5px' }}>{line}</div>
        ))}
      </div>
    </div>
  );
}

export default IdeConsole;