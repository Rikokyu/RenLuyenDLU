# React + Vite

## Development account switcher

To switch between real test accounts without repeatedly entering credentials:

1. Add `VITE_ENABLE_DEV_ACCOUNT_SWITCHER=true` to `frontend/.env.local`.
2. Restart `npm run dev`.
3. Sign in normally once with each test account. The development switcher
   remembers each real session for the current browser tab only.
4. Use the `DEV · Tài khoản test` button to switch accounts. Passwords are not
   stored; sessions use the backend-issued tokens and continue to follow normal
   backend authorization.

The switcher requires Vite development mode, so it remains disabled in
production. Remove the setting from `.env.local` and restart Vite to hide it.
Clear the browser tab session to discard all remembered test sessions.

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Expanding the ESLint configuration

If you are developing a production application, we recommend using TypeScript with type-aware lint rules enabled. Check out the [TS template](https://github.com/vitejs/vite/tree/main/packages/create-vite/template-react-ts) for information on how to integrate TypeScript and [`typescript-eslint`](https://typescript-eslint.io) in your project.
