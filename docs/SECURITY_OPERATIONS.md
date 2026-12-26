# HOLOGEO — segurança e operação

## Status da demonstração

A edição atual é um ambiente de demonstração com dados sintéticos. Não há credenciais SGDC, INPE, provedor S-AIS ou hardware real configurado. Os nomes `[SIM]` e `[MOCK]`, o campo `simulated` e os avisos da interface devem ser preservados até que adaptadores reais sejam validados.

Não existe constelação brasileira dedicada exclusivamente a AIS global em tempo real. SGDC-1 pode apoiar backhaul soberano e estações costeiras; SCD/CBERS/Amazônia-1 apoiam coleta e validação regional. A visão mundial depende de feeds S-AIS globais ou receptores costeiros e deve identificar a origem de cada dado.

## Rede e acesso

- O Compose publica backend e frontend somente em `127.0.0.1`; banco, NATS e Redis não têm porta pública no host.
- Em produção, usar VPN soberana ou rede privada, mTLS entre serviços, RBAC e lista de permissões de origem para a API de comando.
- Mensagens AIS/TLE devem ter origem autenticada, esquema validado, rate limit e trilha de auditoria imutável.
- Segredos devem ficar em gerenciador de segredos ou variáveis protegidas, nunca no frontend, imagens ou commit.
- O CORS aberto e a ausência de autenticação são restritos propositalmente ao mock local. Não expor essa configuração diretamente à internet.

## Banco e telemetria

A migração `db/migrations/001_initial.sql` cria PostGIS, TimescaleDB, histórico `ais_readings`, tabela `vessels_active`, TLEs e snapshots. O store em memória é usado quando `DATABASE_URL` não está definida; o store PostgreSQL é selecionado quando a variável está presente.

Prioridade de merge: leitura mais recente; em empate, menor latência, maior confiança e fonte local/terrestre. O histórico é preservado mesmo quando o marcador ativo muda.

## Órbitas e limitações

O motor usa `github.com/akhenakh/sgp4` para TLEs LEO e calcula posição geodésica, footprint e passagens. Os TLEs incluídos são sintéticos e não devem ser usados para navegação ou operação real. A biblioteca usada não implementa SDP4 para órbitas profundas; SGDC-1 GEO aparece como posição geoestacionária mock separada. Validar erro temporal contra uma referência SGP4/SDP4 antes de afirmar o critério de menos de 1 segundo.

## Snapshot e falha de enlace

O broadcaster local gera 20 snapshots por segundo por padrão. A queda do enlace pausa a ingestão simulada, mantém os últimos contatos e marca `DEGRADED`; o ticker e os comandos MCU continuam independentes da rede. O frontend oferece os botões de contingência para teste.

## Segurança do projetor

Homing, sensores de cúpula, monitoramento de rotação, chave de emergência e relé de intertravamento devem atuar em hardware independente do software. CAN/RS-485 isolado e fontes DC-DC devem separar lógica sensível de potência. O laser permanece desabilitado no mock.

Antes de qualquer teste com laser: isolamento elétrico, óculos e barreiras adequadas, área restrita, parada de emergência testada, carga falsa nos motores e aprovação do responsável técnico. Nenhum comando deste repositório substitui esses procedimentos.

## Verificação

```bash
cd backend
go test ./...
go vet ./...
cd ..
docker compose config
```

Validação em ambiente real deve confirmar: um marcador ativo por MMSI, histórico contínuo, snapshot 15–30 Hz sem trepidação sob atraso, intertravamento cortando laser e distinção visível entre fontes brasileiras e globais.
