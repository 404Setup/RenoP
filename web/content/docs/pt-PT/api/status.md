---
title: API de estado e telemetria
order: 9
category: Referência API
description: Saúde pública, métricas de tempo de execução, instantâneos e diagnóstico protegido
---

# API de estado e telemetria

As respostas de estado utilizam protobuf onde indicado. O estado
de integridade e o tempo de execução são públicos; o diagnóstico de memória requer um administrador e
`server.debug_mode` ativo no arranque do processo.

Os endpoints de estado com esquema devolvem protobuf binário.
`Accept: application/json` não altera aquele formato. Guarde a resposta num ficheiro e descodifique-a com
`InstanceStatus` do esquema correspondente. Os exemplos abaixo mostram valores lógicos
descodificados; os downloads de textos de saúde e os criadores
de perfis mantêm os seus próprios formatos.

```sh
curl --fail -H "Accept: application/x-protobuf" -o instance-status.pb http://localhost:3000/api/status/instance
```

## Hash de integridade e front-end

- **Saúde**: `GET /api/status/health` retorna `"UP"` enquanto o processo está a funcionar.
- **Hash da interface**: `GET /api/status/hash` devolve o hash dos recursos incorporados, utilizado para detetar a
  necessidade de recarregar.

## Estado atual da instância

- **Caminho**: `GET /api/status/instance`
- **Formato**: protobuf `InstanceStatus`.
- **Conteúdo**: versão, tempo de atividade, memória RSS/VSS, utilização do disco, goroutines, topologia da CPU, falhas,
  estado de depuração e
  estado do atualizador.

### Exemplo descodificado

```json
{
  "version": "1.0.0",
  "uptime": 86400,
  "used_memory": 33554432,
  "vss_memory": 268435456,
  "renop_used_disk": 5242880000,
  "disk_used": 107374182400,
  "disk_total": 536870912000,
  "used_threads": 24,
  "logical_cores": 16,
  "failures_count": 0,
  "debug_mode": false
}
```

## Instantâneos históricos e diagnósticos

- **Instantâneos**: `GET /api/status/snapshots` retorna protobuf `StatusSnapshotList`. As amostras contêm carimbo de
  data/hora, memória,
  goroutines, ficheiros abertos e VSS.
- **Perfil da memória heap**: `GET /api/debug/memory/heap` (`?gc=0` desativa a recolha de lixo predefinida).
- **Perfil de alocação**: `GET /api/debug/memory/allocs`.
- **Perfil de goroutina**: `GET /api/debug/memory/goroutine`.
- **Detalhes do ambiente de execução**: `GET /api/debug/memory/runtime` (`?gc=1` executa o GC primeiro).

```json
{
  "snapshots": [
    {
      "timestamp": 1787731200000,
      "used_memory": 33554432,
      "used_threads": 24,
      "open_files": 18,
      "vss_memory": 268435456
    }
  ]
}
```

As respostas pprof binárias podem ser abertas com
`go tool pprof` ou Speedscope. As rotas de diagnóstico devolvem
`403` quando o modo de depuração não estava ativo no início do
processo, mesmo que o chamador seja um administrador.
