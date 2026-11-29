# Frontend CicloBits PCP

Na pasta `frontend/`, execute:

```sh
npm ci
npm run dev
```

O modo de demonstração usa a carga inicial de `backend/data/seed/` e salva as alterações no armazenamento local do navegador.

Para usar o backend Go, inicie a API e execute `npm run dev:api`. O Vite encaminha `/api/v1` para `http://localhost:8080`. Para outro destino local, defina `API_TARGET`. Para gerar um build conectado à API, execute `npm run build -- --mode api`. Por padrão ele usa `/api/v1` na mesma origem. `VITE_API_URL` permite configurar outra base na compilação.

As rotas e os campos seguem `docs/openapi.yaml`. O cliente também aceita as listas com `valores` e os erros aninhados descritos no PDF Contrato de APIs. A disponibilidade das operações no modo API depende das rotas registradas no backend.
