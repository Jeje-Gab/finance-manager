import React from 'react';

export const TagsPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">🏷️ Categorias / Tags</h2>
        <p className="text-gray-600 mb-6">
          Organize suas finanças criando categorias personalizadas.
        </p>

        <div className="bg-purple-50 border-l-4 border-purple-500 p-4 mb-6">
          <p className="text-purple-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-purple-600 text-sm mt-1">
            Em breve você poderá criar, editar e remover categorias customizadas.
          </p>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
          {['Alimentação', 'Transporte', 'Saúde', 'Educação', 'Lazer', 'Moradia', 'Tecnologia', 'Outros'].map((tag, index) => (
            <div key={index} className="bg-gradient-to-r from-purple-100 to-pink-100 p-4 rounded-lg border border-purple-200 text-center">
              <p className="font-semibold text-purple-800">{tag}</p>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};
