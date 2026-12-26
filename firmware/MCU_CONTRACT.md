# HOLOGEO — contrato SBC ↔ MCU

## Escopo

Este documento define o contrato lógico da demonstração. O repositório não contém firmware validado para uma placa específica nem autoriza acionamento de laser. A implementação de referência deve ser verificada em bancada com carga falsa, isolamento elétrico e parada de emergência independente.

## Transporte

- O SBC industrial Linux executa o geoprocessamento e envia snapshots a 20 Hz por padrão, dentro da faixa de 15–30 Hz.
- O MCU STM32H7 ou ESP32-S3 executa FreeRTOS/Klipper ou um laço determinístico equivalente.
- CAN-Bus ou RS-485 isolado conecta SBC e MCU. A falha do enlace de dados não deve interromper homing, leitura de encoders ou intertravamento.
- A rota `GET /api/mcu/snapshot` expõe o mesmo quadro em JSON para testes e adaptação serial.
- As rotas `GET /ws` e `GET /api/events` distribuem snapshots completos ao frontend; elas não são o barramento determinístico do MCU.

## Quadro binário canônico

O CRC32 é calculado sobre 40 bytes. Inteiros e floats usam little-endian. A sequência dos campos é:

| Offset | Tamanho | Campo | Formato |
| --- | ---: | --- | --- |
| 0 | 8 | `sequence` | uint64 |
| 8 | 8 | `timestamp_unix_ms` | int64 |
| 16 | 4 | `rate_hz` | uint32 |
| 20 | 4 | `azimuth_deg` | float32 IEEE-754 |
| 24 | 4 | `elevation_deg` | float32 IEEE-754 |
| 28 | 4 | `prism_deg` | float32 IEEE-754 |
| 32 | 4 | `flags` | uint32 |
| 36 | 4 | reservado | zero |

Bits de `flags`:

- bit 0: homing concluído;
- bit 1: intertravamento ativo, indicando falha ou emergência;
- bit 2: laser habilitado;
- bits 3–31: zero.

O valor publicado em `crc32` é CRC32/IEEE, com polinômio `0xEDB88320`, entrada e saída refletidas e init/xorout `0xFFFFFFFF`, sobre os 40 bytes. O MCU deve descartar quadro com CRC inválido, sequência duplicada ou timestamp fora da janela aceita.

## Comportamento esperado

1. Na inicialização, o MCU executa homing dos eixos antes de aceitar movimento.
2. O SBC envia ângulos e bits de status; o MCU faz o controle local dos motores e a leitura dos encoders.
3. Se o enlace SBC cair, o MCU mantém o último comando seguro ou executa a estratégia de falha definida no projeto de bancada.
4. Cúpula aberta, falha de rotação, falta de homing ou emergência ativa o intertravamento e desabilita o laser por hardware.
5. O reset de emergência só é aceito quando cúpula, rotação e homing estão válidos.
6. O modo mock publica `laser_enabled: false` por padrão. Habilitar laser real exige configuração explícita e validação de segurança.

## Mapeamento CAN sugerido

Usar IDs específicos do projeto e distribuir o quadro canônico em dois quadros de 8 bytes com sequenciamento e CRC próprios, ou usar RS-485 para o quadro completo. O mapeamento CAN não deve alterar bits de segurança nem permitir que um quadro parcial habilite o laser.

## Interfaces de hardware de referência

- SBC: Raspberry Pi CM4/5, Jetson Orin Nano ou x86 industrial.
- MCU: STM32H7 ou ESP32-S3.
- Motores: TMC2209/TMC5160 ou driver BLDC adequado.
- Retroalimentação: encoders ópticos, servo 360°, motor de passo do prisma e atuadores Z.
- Óptica: laser 532 nm com modulação TTL/analógica sincronizada ao encoder e slip ring de 12 vias.
- Tempo: GNSS/PPS para referência UTC.
- Proteção: sensores de fim de curso, relé de intertravamento, chave de emergência e distribuição DC-DC 24 V → 12 V/5 V/3,3 V separando lógica e potência.
