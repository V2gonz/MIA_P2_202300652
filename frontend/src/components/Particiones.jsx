import React from 'react';

const mockParticiones = ['particion1', 'particion2', 'particion3'];

function Particiones() {
  return (
    <div style={{ padding: '10px' }}>
      <h2 style={{ color: '#78dce8' }}>Visualizador del Sistema de Archivos</h2>
      <p style={{ color: '#aaa', marginBottom: '20px' }}>Seleccione la partición que desea visualizar o administrar:</p>

      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '30px' }}>
        {mockParticiones.map((part, index) => (
          <div key={index} style={cardStyle}>
            {/* Ícono de Partición */}
            <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="#78dce8" strokeWidth="2">
              <rect x="3" y="3" width="18" height="18" rx="2"/>
              <path d="M3 15h18M7 19h.01M11 19h.01"/>
            </svg>
            <span style={{ marginTop: '10px', fontSize: '14px', fontWeight: 'bold' }}>{part}</span>
            
            <div style={{ display: 'flex', flexDirection: 'column', gap: '5px', marginTop: '12px', width: '100%' }}>
              <button onClick={() => alert(`Montando ${part}`)} style={btnMini('#ab9df2')}>Mount</button>
              <button onClick={() => alert(`Formateando ${part}`)} style={btnMini('#ff6188')}>MKFS (Full)</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

// 🌟 ESTILOS AGREGADOS CORRRECTAMENTE AQUÍ:
const cardStyle = {
  display: 'flex',
  flexDirection: 'column',
  alignItems: 'center',
  backgroundColor: '#1e1e1e',
  padding: '20px',
  borderRadius: '8px',
  width: '120px',
  border: '1px solid #333',
  textAlign: 'center'
};

const btnMini = (bg) => ({ 
  padding: '6px 8px', 
  backgroundColor: bg, 
  color: '#000', 
  border: 'none', 
  borderRadius: '3px', 
  cursor: 'pointer', 
  fontSize: '12px', 
  fontWeight: 'bold' 
});

export default Particiones;