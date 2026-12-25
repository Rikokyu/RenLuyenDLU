const DEV_SESSIONS_KEY = "renluyen-dev-account-sessions";

export function isDevAccountSwitcherEnabled() {
  return (
    import.meta.env.DEV &&
    import.meta.env.VITE_ENABLE_DEV_ACCOUNT_SWITCHER === "true"
  );
}

export function getDevAccountSessions() {
  if (!isDevAccountSwitcherEnabled()) return [];

  try {
    const sessions = JSON.parse(
      sessionStorage.getItem(DEV_SESSIONS_KEY) || "[]",
    );
    return Array.isArray(sessions)
      ? sessions.filter((session) => session?.token && session?.user)
      : [];
  } catch {
    return [];
  }
}

export function saveDevAccountSession(session) {
  if (!isDevAccountSwitcherEnabled() || !session?.token || !session?.user) {
    return;
  }

  const identity = String(
    session.user.id || session.user.email || session.user.username || "",
  );
  if (!identity) return;

  const sessions = getDevAccountSessions().filter(
    (saved) =>
      String(saved.user.id || saved.user.email || saved.user.username || "") !==
      identity,
  );
  sessions.push(session);
  sessionStorage.setItem(DEV_SESSIONS_KEY, JSON.stringify(sessions));
}

export function removeDevAccountSession(session) {
  if (!isDevAccountSwitcherEnabled()) return;

  const identity = String(
    session?.user?.id || session?.user?.email || session?.user?.username || "",
  );
  const sessions = getDevAccountSessions().filter(
    (saved) =>
      String(saved.user.id || saved.user.email || saved.user.username || "") !==
      identity,
  );
  sessionStorage.setItem(DEV_SESSIONS_KEY, JSON.stringify(sessions));
}
