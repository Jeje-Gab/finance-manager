import React from 'react';

export const SimulationPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">🔮 Simulação Financeira</h2>
        <p className="text-gray-600 mb-6">
          Simule o impacto de novas despesas parceladas no seu orçamento.
        </p>

        <div className="bg-indigo-50 border-l-4 border-indigo-500 p-4 mb-6">
          <p className="text-indigo-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-indigo-600 text-sm mt-1">
            Em breve você poderá simular parcelamentos e ver o impacto no seu saldo.
          </p>
        </div>

        <div className="bg-gradient-to-br from-indigo-50 to-purple-100 p-6 rounded-lg border border-indigo-200">
          <h3 className="font-semibold text-indigo-800 mb-4">Como funciona?</h3>
          <ul className="space-y-2 text-indigo-700">
            <li className="flex items-start">
              <span className="mr-2">1️⃣</span>
              <span>Informe o valor total da compra</span>
            </li>
            <li className="flex items-start">
              <span className="mr-2">2️⃣</span>
              <span>Escolha o número de parcelas</span>
            </li>
            <li className="flex items-start">
              <span className="mr-2">3️⃣</span>
              <span>Veja o impacto mensal no seu orçamento</span>
            </li>
            <li className="flex items-start">
              <span className="mr-2">4️⃣</span>
              <span>Receba alertas de risco (OK, ATENÇÃO, RISCO)</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
};
