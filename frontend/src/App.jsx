import React, { useState } from 'react';
import Login from './components/Login';
import Discos from './components/Discos';
import Particiones from './components/Particiones';
import Explorador from './components/Explorador';
import Reportes from './components/Reportes';

function App() {
  // Estado para controlar qué ventana estás probando/viendo
  const [vistaActual, setVistaActual] = useState('login');

  return (
    <div style={{ backgroundColor: '#121212', minHeight: '100vh', color: '#fff', fontFamily: 'sans-serif' }}>
      
      {/* 🧭 BARRA DE NAVEGACIÓN TEMPORAL PARA PRUEBAS */}
      <nav style={{ 
        display: 'flex', 
        gap: '10px', 
        padding: '10px 20px', 
        backgroundColor: '#1e1e1e', 
        borderBottom: '1px solid #333' 
      }}>
        <button onClick={() => setVistaActual('login')} style={btnTab(vistaActual === 'login')}>1. Login</button>
        <button onClick={() => setVistaActual('discos')} style={btnTab(vistaActual === 'discos')}>2. Discos</button>
        <button onClick={() => setVistaActual('particiones')} style={btnTab(vistaActual === 'particiones')}>3. Particiones</button>
        <button onClick={() => setVistaActual('explorador')} style={btnTab(vistaActual === 'explorador')}>4. Explorador</button>
        <button onClick={() => setVistaActual('reportes')} style={btnTab(vistaActual === 'reportes')}>5. Reportes</button>
      </nav>

      {/* 📺 CONTENEDOR DINÁMICO DE VISTAS */}
      <div style={{ padding: '30px' }}>
        {vistaActual === 'login' && <Login />}
        {vistaActual === 'discos' && <Discos />}
        {vistaActual === 'particiones' && <Particiones />}
        {vistaActual === 'explorador' && <Explorador />}
        {vistaActual === 'reportes' && <Reportes />}
      </div>
    </div>
  );
}

// Estilos rápidos para los botones de pestañas
const btnTab = (activo) => ({
  padding: '8px 16px',
  backgroundColor: activo ? '#fc9867' : '#2d2d2d',
  color: activo ? '#000' : '#fff',
  border: 'none',
  borderRadius: '4px',
  cursor: 'pointer',
  fontWeight: 'bold',
  transition: '0.2s'
});

export default App;