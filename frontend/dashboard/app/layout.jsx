import "./globals.css";

export const metadata = {
  title: "finlab · dashboard",
  description:
    "Saldo, despesas por categoria e busca semântica de lançamentos (Semana 2 do finlab).",
};

export default function LayoutRaiz({ children }) {
  return (
    <html lang="pt-BR">
      <body>{children}</body>
    </html>
  );
}
