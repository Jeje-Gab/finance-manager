import React from 'react';

export const ReportsPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">📑 Relatórios e Exportação</h2>
        <p className="text-gray-600 mb-6">
          Gere relatórios detalhados e exporte seus dados para Excel.
        </p>

        <div className="bg-teal-50 border-l-4 border-teal-500 p-4 mb-6">
          <p className="text-teal-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-teal-600 text-sm mt-1">
            Em breve você poderá exportar extratos em formato Excel (.xlsx).
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="bg-gradient-to-br from-teal-50 to-cyan-100 p-6 rounded-lg border border-teal-200">
            <h3 className="font-semibold text-teal-800 mb-2">📊 Extrato Mensal</h3>
            <p className="text-teal-600 text-sm mb-3">Relatório completo do mês</p>
            <button className="bg-teal-600 text-white px-4 py-2 rounded hover:bg-teal-700 transition text-sm">
              Gerar Extrato
            </button>
          </div>
          <div className="bg-gradient-to-br from-blue-50 to-indigo-100 p-6 rounded-lg border border-blue-200">
            <h3 className="font-semibold text-blue-800 mb-2">📅 Extrato Personalizado</h3>
            <p className="text-blue-600 text-sm mb-3">Escolha o período desejado</p>
            <button className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 transition text-sm">
              Personalizar
            </button>
          </div>
        </div>

        <div className="mt-6 bg-gray-50 p-4 rounded-lg">
          <h4 className="font-semibold text-gray-800 mb-2">📥 O que será incluído no relatório:</h4>
          <ul className="text-gray-600 text-sm space-y-1">
            <li>✅ Resumo financeiro (entradas, despesas, saldo)</li>
            <li>✅ Listagem detalhada de todas as transações</li>
            <li>✅ Análise por categorias</li>
            <li>✅ Gráficos e estatísticas</li>
            <li>✅ Formato Excel (.xlsx) profissional</li>
          </ul>
        </div>
      </div>
    </div>
  );
};
