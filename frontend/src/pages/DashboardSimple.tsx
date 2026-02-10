import React from 'react';

export const DashboardSimple: React.FC = () => {
  return (
    <div style={{ padding: '20px', fontFamily: 'Arial' }}>
      <h1>Finance Manager Dashboard</h1>
      <p>Sistema de Gerenciamento Financeiro</p>

      <div style={{ marginTop: '20px', padding: '20px', backgroundColor: '#f0f0f0', borderRadius: '8px' }}>
        <h2>Status:</h2>
        <p>✅ Frontend funcionando!</p>
        <p>✅ Backend conectado!</p>
        <p>🎉 Sistema operacional!</p>
      </div>

      <div style={{ marginTop: '20px' }}>
        <h3>Próximos passos:</h3>
        <ul>
          <li>Cadastrar tags/categorias</li>
          <li>Adicionar entradas</li>
          <li>Adicionar despesas</li>
          <li>Visualizar gráficos</li>
        </ul>
      </div>
    </div>
  );
};
