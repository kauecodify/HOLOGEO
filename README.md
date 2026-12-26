# HOLOGEO

<img width="2688" height="1512" alt="Gemini_Generated_Image (26)" src="https://github.com/user-attachments/assets/5e023234-8384-4d36-a55a-d7795de4e7e1" />

Para integrar o **controle da camada via satélites brasileiros** ao sistema **HOLOGEO** com foco em **visualização mundial**, é necessário separar o que os satélites brasileiros efetivamente cobrem (telecomunicações, observação da Terra e coleta de dados ambientais) do que é necessário para o rastreamento marítimo global (AIS satelital).

### 1. Papel Real dos Satélites Brasileiros na Arquitetura

Não existe hoje uma constelação brasileira dedicada exclusivamente a AIS global em tempo real, mas ativos nacionais podem compor a **camada de backhaul (enlace), observação e coleta regional**:

* **SGDC-1 (Telebras / Forças Armadas):** Satélite geoestacionário com cobertura em **banda Ka** (uso civil/internet) e **banda X** (uso militar/estratégico) focado no território brasileiro e águas jurisdicionais (Amazônia Azul). Na arquitetura, atua como **enlace de backhaul soberano** para ligar estações costeiras e radares/receptores AIS terrestres ao servidor central do HOLOGEO, reduzindo dependência de cabos submarinos ou satélites estrangeiros.
* **SCD-1 / SCD-2 e CBERS-4 / 4A (INPE):**
  * **SCD-1/2** coletam dados de plataformas ambientais (PCDs), boias oceânicas e estações meteorológicas.
  * **CBERS-4 / 4A** (e a linha **Amazônia-1**) fornecem **imagens ópticas** úteis para cruzar e validar "navios fantasmas" (*dark ships* que desligam o transponder AIS) sobre áreas específicas, mas não fornecem atualização global contínua segundo a segundo.
* **Lacuna para Visualização Mundial (S-AIS):** Para plotar *todos os navios do mundo em tempo real* no globo holográfico, a camada de ingestão precisa combinar o **backhaul/validação nacional** com **feeds orbitais S-AIS globais** (ex.: Spire, Orbcomm, exactEarth/MarineTraffic) ou uma rede distribuída de receptores VHF/SDR costeiros.

---

### 2. Arquitetura da Camada de Controle (Satélites BR + Merge Global)

```text
[Estações Costeiras / Boias PCD / SDR VHF] ──(SGDC Banda X/Ka ou SCD)──┐
[Feeds Globais S-AIS (Constelações LEO)] ─────────────────────────────┼──► [Ingestão & Merge (Rust/Go + SGP4 + PostGIS)]
[Catálogo Óptico (CBERS / Amazônia-1)] ─────(Validação de imagem)─────┘               │
                                                                                      ▼
[Controlador Real-Time (Klipper / FreeRTOS)] ◄──(CAN / RS-485)── [Pipeline 3D / Projeção Holográfica]
```

<img width="2688" height="1512" alt="Gemini_Generated_Image (27)" src="https://github.com/user-attachments/assets/0cf68f45-51ba-4a37-a7cf-124f8b7b0456" />


| Subcamada | Ativo / Tecnologia | Função no Controle |
| :--- | :--- | :--- |
| **Enlace Soberano (Backhaul)** | SGDC (Telebras / banda X ou Ka) | Transportar telemetria AIS costeira e comandos de sincronismo entre estações remotas e o datacenter no Brasil |
| **Validação e Telemetria Nacional** | SCD-1/2 + Amazônia-1 / CBERS | Enriquecer o mapa com dados oceânicos (correntes, ventos, boias) e confirmar embarcações sem sinal AIS em trechos monitorados |
| **Cobertura Marítima Mundial** | Feeds S-AIS (LEO globais) + TLE/SGP4 | Garantir posição, rumo e velocidade de toda a frota mundial com cálculo de janela de passagem orbital |
| **Controle de Movimento (Hardware)** | FreeRTOS / Klipper (STM32 ou ESP32) | Garantir rotação suave dos prismas e alinhamento do meridiano de referência no globo, isolado de picos de rede |

---

<img width="2688" height="1512" alt="Gemini_Generated_Image (32)" src="https://github.com/user-attachments/assets/78b0e64c-b060-4c7f-8d37-ab79b1db2e09" />

### 3. Passo a Passo para Implementar o Controle da Camada

1. **Estruturar o barramento de ingestão híbrido (Brasil + Global):**
   * Configure um serviço de ingestão com dois *drivers* independentes: um conector **nacional** (recebendo telemetria de estações costeiras via SGDC/VPN soberana e metadados do INPE) e um conector **global** (S-AIS em formato NMEA/JSON).
   * *Critério de validação:* cada mensagem entra normalizada com `MMSI`, `latitude`, `longitude`, `timestamp UTC` e tag `source` (`BR_SGDC`, `INPE_CBERS`, `GLOBAL_SAIS`).

<img width="2688" height="1512" alt="Gemini_Generated_Image (31)" src="https://github.com/user-attachments/assets/b3bdfac1-4bed-4c8d-8714-c030238b842f" />

2. **Propagar órbitas brasileiras e globais via SGP4:**
   * Carregue os arquivos **TLE** atualizados dos satélites brasileiros (SGDC, SCD-1/2, Amazônia-1, CBERS-4/4A) junto aos satélites de S-AIS globais no motor em Rust/Python.
   * Calcule a **pegada de cobertura (*footprint*)** de cada satélite em tempo real para exibir no holograma quais regiões estão sendo lidas ou transmitidas naquele instante.
   * *Critério de validação:* projeção precisa da órbita sobre o equador e meridianos com erro temporal inferior a 1 segundo.

3. **Aplicar *merge* e deduplicação geoespacial:**
   * Quando um navio na costa brasileira for detectado tanto por uma estação costeira (via SGDC) quanto por um satélite global, o motor de *merge* no PostGIS/Timescale prioriza o pacote com **menor latência e maior precisão** (terrestre/local > satelital).
   * *Critério de validação:* apenas um marcador ativo por navio no globo, mantendo o histórico de rota contínuo.

<img width="2688" height="1512" alt="Gemini_Generated_Image (30)" src="https://github.com/user-attachments/assets/3857ea83-1780-413c-810c-fd81b6d7321c" />

4. **Sincronizar o quadro com o projetor holográfico:**
   * Envie ao controlador motorizado apenas um **snapshot leve e fixo** (ex.: 15 a 30 Hz de posição de tela), enquanto o servidor de geoprocessamento processa milhares de pacotes por segundo em paralelo.
   * *Critério de validação:* mesmo com queda ou atraso momentâneo no enlace satelital, a motorização e o *homing* dos prismas permanecem estáveis sem trepidação.

<img width="2688" height="1512" alt="Gemini_Generated_Image (29)" src="https://github.com/user-attachments/assets/bed4bcc4-e734-4cc8-88bd-3c9b78bc9e67" />

Para conectar o **projeto mecânico e óptico do projetor holográfico (HOLOGEO)** à **camada de ingestão e controle via satélites** (SGDC / S-AIS / SBC), as peças adicionais que fazem a ponte entre o hardware mecânico já detalhado e o sistema de dados em tempo real dividem-se em **4 grupos essenciais**:

---

### 5. Subsistema de Computação e Controle (Borda Local)
* **SBC / Mini-PC Industrial (ex.: Raspberry Pi Compute Module 4/5, Jetson Orin Nano ou mini-PC x86):** Executa o Linux embarcado, o *parser* geoespacial (SGP4 + deduplicação AIS) e o motor de renderização 3D antes de enviar os comandos ao controlador motorizado.
* **MCU de Tempo Real (ex.: STM32H7 ou ESP32-S3 com FreeRTOS/Klipper):** Faz a leitura determinística dos *encoders* ópticos e controla o servo motor 360°, o motor de passo do prisma e os atuadores do eixo Z sem sofrer atrasos do sistema operacional.
* **Placa Driver de Potência e Microstepping (ex.: TMC2209 / TMC5160 ou driver BLDC dedicado):** Converte os sinais lógicos da MCU na corrente necessária para acionar os motores sem ruído eletromagnético nem perda de passo.

### 6. Interface de Comunicação e Sincronismo Óptico
* **Transceptor CAN-Bus / RS-485 isolado:** Garante comunicação imune a interferências entre o SBC de geoprocessamento e a MCU dos motores.
* **Driver de Modulação Laser TTL / Analógico (532 nm):** Controla o chaveamento ultrarrápido dos 4 emissores laser em sincronia exata com o ângulo lido pelo *encoder* óptico e transmitido pelo *slip ring* (anel coletor de 12 vias).
* **Placa de Distribuição e Regulação DC-DC (24V → 12V / 5V / 3.3V):** Alimenta separadamente a lógica sensível (MCU/encoders/lasers) e a potência (motores e *coolers* 40 mm), evitando quedas de tensão durante picos de rotação.

<img width="2688" height="1512" alt="Gemini_Generated_Image (28)" src="https://github.com/user-attachments/assets/15673ff3-1403-42cc-9292-d4ea8f347507" />

### 7. Aquisição de Dados Satelitais e Enlace Soberano
* **Terminal / Modem Satelital Banda Ka ou Banda X (ou Roteador VPN Industrial conectado ao enlace SGDC):** Estabelece o link de *backhaul* para receber telemetria costeira e comandos do servidor central.
* **Receptor SDR (Software Defined Radio) Dual-Channel AIS + Antena VHF Marítima (161,975 / 162,025 MHz) com filtro SAW/LNA:** Opcional para captação local direta de embarcações próximas à costa e validação em tempo real junto aos *feeds* orbitais S-AIS.
* **Módulo GNSS / PPS (GPS + BeiDou + Galileo com saída *Pulse Per Second*):** Fornece referência de tempo atômico (UTC) de microssegundos para sincronizar a propagação orbital SGP4 e o *timestamp* dos navios no globo holográfico.

### 8. Cabeamento, Proteção e Integração Física
* **Chicotes blindados com malha de aterramento e conectores travantes (JST-GH / GX12 / M12):** Evitam mau contato por vibração mecânica na base do projetor.
* **Sensores de Fim de Curso Ópticos / Hall (*Homing*):** Definem o ponto zero absoluto da rotação (meridiano de referência) e do curso vertical (eixo Z) sempre que o equipamento é ligado.
* **Relé de Intertravamento de Segurança (Interlock) e Chave de Emergência:** Corta imediatamente a alimentação dos diodos laser caso a cúpula óptica seja aberta ou ocorra falha de rotação do prisma[cite: 21, 30, 33].

---

Ⓡ
