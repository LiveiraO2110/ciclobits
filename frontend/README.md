# Frontend CicloBits PCP

Inicie a API Go. Em outro terminal, na pasta `frontend/`, execute:

```sh
npm ci
npm run dev
```

O Vite encaminha `/api/v1` para `http://localhost:8080`. Para outro destino local, defina `API_TARGET`. Para gerar o build, execute `npm run build`. Por padrão, ele consulta `/api/v1` na mesma origem. `VITE_API_URL` permite configurar outra base na compilação.

As rotas e os campos seguem `docs/openapi.yaml`. O cliente também aceita as listas com `valores` e os erros aninhados descritos no PDF Contrato de APIs. A disponibilidade das operações no modo API depende das rotas registradas no backend.
