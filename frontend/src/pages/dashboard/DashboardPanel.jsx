export default function DashboardPanel({ title, subtitle, children, className = "" }) {
  return (
    <article className={`dashboard-panel ${className}`.trim()}>
      <header>
        <div>
          <h2>{title}</h2>
          {subtitle && <p>{subtitle}</p>}
        </div>
      </header>
      {children}
    </article>
  );
}

export function SummaryCard({ label, value, note, icon }) {
  return (
    <article className="student-summary">
      <span>{label}</span>
      <strong>{value}</strong>
      <small>{note}</small>
      <b>{icon}</b>
    </article>
  );
}
