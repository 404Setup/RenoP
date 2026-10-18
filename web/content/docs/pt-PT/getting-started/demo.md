---
title: Modo de demonstração
order: 5
category: Primeiros passos
description: Explore os dados predefinidos sem alterar o conjunto de dados de demonstração
---

# Modo de demonstração

Execute `--demo` para criar um conjunto de dados predefinido
isolado na primeira inicialização e, em seguida, forneça-o de
leitura apenas. O formulário de login é previamente preenchido
com `admin` / `12345678` . As predefinições abrangem contas,
sessões, equipas, pacotes Maven/Cargo/npm/Docker, metadados de
ficheiros, avaliações, tickets, quotas, notificações,
estatísticas, registos de auditoria e histórico de e-mail.

```bash
./renop --demo
./renop --demo --demo-temp
```

Utilize `--demo --demo-temp` para guardar as definições do
sistema e as definições do repositório. Estas edições persistem;
reinicie apenas com `--demo` para os apresentar de leitura
apenas. `--demo-temp` por si só é rejeitado. Outras mutações de
conta/conteúdo e gravações de registo permanecem desativadas em
ambos os modos.

Os ficheiros padrão são `renop-demo.db` e
`renop-demo-settings.db` , substituídos por
`RENOP_DEMO_DATABASE` e `RENOP_DEMO_SETTINGS_DB` . Os dados
normais de instalação são separados. Os conjuntos de dados de
demonstração existentes são mantidos, incluindo um conjunto de
repositório vazio. Apenas são criadas bases de dados: os
downloads de artefactos e as visualizações de documentação não
estão disponíveis e nenhum artefacto, índice ou ficheiro de
registo é gravado. As sessões de autenticação permanecem na
memória de processo limitada; as linhas de sessão predefinidas
não podem iniciar sessão.

`GET /api/demo` retorna binário protobuf `DemoInfo` com
`enabled` , `temporary` e as credenciais de demonstração
pública. No modo normal, não contém credenciais. As mutações
rejeitadas utilizam `403` e `demo_read_only` ; artefactos
indisponíveis utilizam `demo_file_unavailable` . Os
trabalhadores de correio em segundo plano, espelho, manutenção e
atualização não são executados.
