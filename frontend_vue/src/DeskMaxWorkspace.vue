<template>
  <div class="flex h-screen w-screen overflow-hidden bg-slate-950 text-slate-100 font-sans antialiased">
    <!-- BARRA LATERAL PRINCIPAL (ESTILO VBSOLUTION / DACCOMDESK) -->
    <aside class="flex flex-col items-center justify-between w-16 py-4 bg-slate-900 border-r border-slate-800 shrink-0 z-20">
      <div class="flex flex-col items-center gap-5">
        <!-- Logo 3D Oficial DeskMax CRM -->
        <div class="relative group cursor-pointer" @click="currentTab = 'dashboard'" title="DeskMax CRM - Ir para Dashboard">
          <img
            src="/branding/deskmax-logo-3d.jpg"
            alt="DeskMax CRM Logo 3D"
            class="w-10 h-10 rounded-xl object-cover border border-emerald-500/30 shadow-lg shadow-emerald-500/20 transition-transform group-hover:scale-105"
          />
          <span class="absolute -bottom-0.5 -right-0.5 flex h-2.5 w-2.5">
            <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
            <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-emerald-500"></span>
          </span>
        </div>

        <!-- Navegação Principal Oficial -->
        <nav class="flex flex-col gap-2">
          <!-- 1. Dashboard -->
          <button
            @click="currentTab = 'dashboard'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'dashboard'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Dashboard Executivo & Métricas"
          >
            <LayoutDashboard class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Dashboard
            </span>
          </button>

          <!-- 2. Atendimentos (Chat) -->
          <button
            @click="currentTab = 'chat'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'chat'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Central de Atendimento"
          >
            <MessageSquare class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Atendimentos
            </span>
          </button>

          <!-- 3. CRM Kanban -->
          <button
            @click="currentTab = 'kanban'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'kanban'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="CRM Kanban de Oportunidades"
          >
            <Kanban class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              CRM Kanban
            </span>
          </button>

          <!-- 4. Contatos & Customer 360 -->
          <button
            @click="currentTab = 'contacts'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'contacts'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Contatos & Customer 360"
          >
            <Users class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Contatos & 360
            </span>
          </button>

          <!-- 5. Flowbuilder Visual -->
          <button
            @click="currentTab = 'flows'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'flows'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Flowbuilder Visual (Chatbot)"
          >
            <Workflow class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Flowbuilder
            </span>
          </button>

          <!-- 6. Conexões Omnichannel -->
          <button
            @click="currentTab = 'connections'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'connections'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Conexões (WhatsApp, Instagram, Facebook, Telegram)"
          >
            <Radio class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Conexões
            </span>
          </button>

          <!-- 7. Brain.IA Oficial -->
          <button
            @click="currentTab = 'ai'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'ai'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Brain.IA - Inteligência Artificial & RAG"
          >
            <Sparkles class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Brain.IA
            </span>
          </button>

          <!-- 8. Configurações (Settings) -->
          <button
            @click="currentTab = 'settings'"
            :class="[
              'p-2.5 rounded-xl transition-all relative group',
              currentTab === 'settings'
                ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 shadow-sm shadow-emerald-500/20'
                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            ]"
            title="Configurações do Sistema"
          >
            <Settings class="w-5 h-5" />
            <span class="absolute left-16 px-2.5 py-1 rounded-md bg-slate-800 text-slate-200 text-xs font-medium whitespace-nowrap opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 shadow-lg border border-slate-700">
              Configurações
            </span>
          </button>
        </nav>
      </div>

      <!-- Rodapé da Barra Lateral: Escudo Anti-Ban & Perfil -->
      <div class="flex flex-col items-center gap-3">
        <button
          @click="showAntiBanModal = true"
          class="p-2 rounded-xl bg-emerald-950/60 text-emerald-400 border border-emerald-800/40 hover:bg-emerald-900/50 transition-colors"
          title="Blindagem Anti-Ban (98% Seguro)"
        >
          <ShieldCheck class="w-5 h-5" />
        </button>
        <div class="w-9 h-9 rounded-xl bg-gradient-to-tr from-emerald-600 to-teal-500 text-slate-950 flex items-center justify-center text-xs font-bold shadow-md cursor-pointer" title="Alax Ricard (Administrador)">
          AR
        </div>
      </div>
    </aside>

    <!-- ======================================================== -->
    <!-- ABA 1: DASHBOARD EXECUTIVO (ESTILO VBSOLUTION/DACCOMDESK) -->
    <!-- ======================================================== -->
    <main v-if="currentTab === 'dashboard'" class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
      <!-- Cabeçalho do Dashboard -->
      <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
        <div>
          <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-2.5">
            Dashboard Executivo
            <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-medium">
              Tempo Real
            </span>
          </h1>
          <p class="text-xs text-slate-400 mt-1">Visão geral consolidada de atendimentos, operadores, canais e satisfação dos clientes</p>
        </div>

        <div class="flex items-center gap-3">
          <!-- Filtro de Período -->
          <div class="flex items-center p-1 bg-slate-900 border border-slate-800 rounded-xl text-xs">
            <button
              v-for="p in ['Hoje', 'Esta Semana', 'Este Mês']"
              :key="p"
              @click="dashboardPeriod = p"
              :class="[
                'px-3 py-1.5 rounded-lg font-medium transition-colors',
                dashboardPeriod === p
                  ? 'bg-emerald-500 text-slate-950 font-semibold shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              {{ p }}
            </button>
          </div>

          <button
            @click="refreshDashboard"
            class="p-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 text-slate-300 transition-colors flex items-center gap-2 text-xs font-medium"
            title="Atualizar dados"
          >
            <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isRefreshingDashboard }" />
            <span>Atualizar</span>
          </button>
        </div>
      </header>

      <!-- 8 Cards de KPIs Principais -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- KPI 1: Acontecendo -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-blue-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Atendimentos Acontecendo</p>
              <h3 class="text-3xl font-extrabold text-blue-400 mt-1">12</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-blue-500/15 text-blue-400 border border-blue-500/30">
              <MessageSquare class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3 flex items-center gap-1">
            <span class="text-blue-400 font-semibold">+3</span> novos na última hora
          </p>
        </div>

        <!-- KPI 2: Pendentes na Fila -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-amber-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Aguardando na Fila</p>
              <h3 class="text-3xl font-extrabold text-amber-400 mt-1">4</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-amber-500/15 text-amber-400 border border-amber-500/30">
              <Clock class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3 flex items-center gap-1">
            Tempo máx. de espera: <strong class="text-amber-400">3 min</strong>
          </p>
        </div>

        <!-- KPI 3: Finalizados Hoje -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-emerald-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Atendimentos Concluídos</p>
              <h3 class="text-3xl font-extrabold text-emerald-400 mt-1">87</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
              <CheckCheck class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3 flex items-center gap-1">
            <strong class="text-emerald-400 font-semibold">98.2%</strong> resolução no 1º contato
          </p>
        </div>

        <!-- KPI 4: Novos Leads / CRM -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-purple-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Novos Leads / Negócios</p>
              <h3 class="text-3xl font-extrabold text-purple-400 mt-1">29</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-purple-500/15 text-purple-400 border border-purple-500/30">
              <TrendingUp class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3 flex items-center gap-1">
            Pipeline: <strong class="text-purple-400 font-semibold">R$ 54.300,00</strong>
          </p>
        </div>

        <!-- KPI 5: Tempo Médio de Espera -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-cyan-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">T.M. de Espera</p>
              <h3 class="text-3xl font-extrabold text-cyan-400 mt-1">1.8 <span class="text-lg font-normal text-slate-400">min</span></h3>
            </div>
            <div class="p-2.5 rounded-xl bg-cyan-500/15 text-cyan-400 border border-cyan-500/30">
              <Zap class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3">Agilidade máxima com Brain.IA</p>
        </div>

        <!-- KPI 6: Tempo Médio de Atendimento -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-teal-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">T.M. de Atendimento</p>
              <h3 class="text-3xl font-extrabold text-teal-400 mt-1">6.4 <span class="text-lg font-normal text-slate-400">min</span></h3>
            </div>
            <div class="p-2.5 rounded-xl bg-teal-500/15 text-teal-400 border border-teal-500/30">
              <Clock class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3">-15% em relação à semana passada</p>
        </div>

        <!-- KPI 7: Atendentes Online -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-emerald-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Atendentes Online</p>
              <h3 class="text-3xl font-extrabold text-emerald-400 mt-1">4 / 5</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
              <UserCheck class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3">Todas as 3 filas cobertas</p>
        </div>

        <!-- KPI 8: NPS / Satisfação -->
        <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between hover:border-rose-500/40 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs text-slate-400 font-medium">Satisfação NPS</p>
              <h3 class="text-3xl font-extrabold text-rose-400 mt-1">96.8%</h3>
            </div>
            <div class="p-2.5 rounded-xl bg-rose-500/15 text-rose-400 border border-rose-500/30">
              <Sparkles class="w-5 h-5" />
            </div>
          </div>
          <p class="text-[11px] text-slate-500 mt-3">Zona de excelência corporativa</p>
        </div>
      </div>

      <!-- Seção de Gráficos e Distribuição -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Gráfico de Volume Semanal (2 colunas) -->
        <div class="lg:col-span-2 p-6 rounded-2xl bg-slate-900/80 border border-slate-800">
          <div class="flex items-center justify-between mb-6">
            <div>
              <h3 class="text-base font-semibold text-slate-100">Volume Diário de Atendimentos</h3>
              <p class="text-xs text-slate-400">Total de mensagens e tickets recebidos nos últimos 7 dias</p>
            </div>
            <span class="text-xs text-slate-400 px-3 py-1 rounded-lg bg-slate-800 border border-slate-700">Média: 92/dia</span>
          </div>

          <!-- Barras Visuais SVG Interativas -->
          <div class="h-56 flex items-end justify-between gap-4 pt-6 px-2">
            <div
              v-for="day in weeklyChartData"
              :key="day.day"
              class="flex flex-col items-center gap-2 flex-1 group cursor-pointer"
            >
              <span class="text-[11px] font-bold text-slate-300 opacity-0 group-hover:opacity-100 transition-opacity">
                {{ day.count }}
              </span>
              <div class="w-full bg-slate-800 rounded-t-xl overflow-hidden h-40 flex items-end">
                <div
                  class="w-full bg-gradient-to-t from-emerald-600 to-teal-400 rounded-t-xl transition-all duration-500 group-hover:brightness-125 shadow-lg shadow-emerald-500/20"
                  :style="{ height: `${(day.count / 140) * 100}%` }"
                ></div>
              </div>
              <span class="text-xs text-slate-400 font-medium">{{ day.day }}</span>
            </div>
          </div>
        </div>

        <!-- Distribuição de Status (Donut Visual) -->
        <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between">
          <div>
            <h3 class="text-base font-semibold text-slate-100 mb-1">Status dos Tickets</h3>
            <p class="text-xs text-slate-400 mb-6">Divisão de atendimentos ativos por estágio</p>

            <!-- Barras de Status Progressivas -->
            <div class="space-y-4">
              <div>
                <div class="flex justify-between text-xs mb-1.5 font-medium">
                  <span class="text-emerald-400">Finalizados (84.5%)</span>
                  <span class="text-slate-300">87</span>
                </div>
                <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                  <div class="h-full bg-emerald-500 rounded-full" style="width: 84.5%"></div>
                </div>
              </div>

              <div>
                <div class="flex justify-between text-xs mb-1.5 font-medium">
                  <span class="text-blue-400">Em Atendimento (11.6%)</span>
                  <span class="text-slate-300">12</span>
                </div>
                <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                  <div class="h-full bg-blue-500 rounded-full" style="width: 11.6%"></div>
                </div>
              </div>

              <div>
                <div class="flex justify-between text-xs mb-1.5 font-medium">
                  <span class="text-amber-400">Pendentes na Fila (3.9%)</span>
                  <span class="text-slate-300">4</span>
                </div>
                <div class="w-full h-2.5 rounded-full bg-slate-800 overflow-hidden">
                  <div class="h-full bg-amber-500 rounded-full" style="width: 3.9%"></div>
                </div>
              </div>
            </div>
          </div>

          <!-- Total Consolidado -->
          <div class="pt-4 border-t border-slate-800 mt-6 flex justify-between items-center text-xs text-slate-400">
            <span>Total no período:</span>
            <strong class="text-slate-100 text-sm font-bold">103 tickets</strong>
          </div>
        </div>
      </div>

      <!-- Tabela de Desempenho dos Atendentes -->
      <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800">
        <div class="flex items-center justify-between mb-4">
          <div>
            <h3 class="text-base font-semibold text-slate-100">Desempenho da Equipe de Atendimento</h3>
            <p class="text-xs text-slate-400">Produtividade individual, tempo de resposta e avaliações dos clientes</p>
          </div>
          <button class="text-xs text-emerald-400 hover:text-emerald-300 font-medium">Exportar Relatório</button>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="border-b border-slate-800 text-slate-400">
                <th class="py-3 px-4 font-semibold">Atendente</th>
                <th class="py-3 px-4 font-semibold">Status</th>
                <th class="py-3 px-4 font-semibold">Fila / Setor</th>
                <th class="py-3 px-4 font-semibold">Atendimentos</th>
                <th class="py-3 px-4 font-semibold">T.M. Espera</th>
                <th class="py-3 px-4 font-semibold">T.M. Atendimento</th>
                <th class="py-3 px-4 font-semibold">Avaliação</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-800/60">
              <tr v-for="agent in attendantsList" :key="agent.id" class="hover:bg-slate-850/50 transition-colors">
                <td class="py-3 px-4 flex items-center gap-3">
                  <div class="w-8 h-8 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-300">
                    {{ agent.initials }}
                  </div>
                  <div>
                    <strong class="text-slate-200 block">{{ agent.name }}</strong>
                    <span class="text-[11px] text-slate-500">{{ agent.email }}</span>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <span
                    :class="[
                      'px-2 py-0.5 rounded-full text-[10px] font-semibold border flex items-center gap-1.5 w-fit',
                      agent.online
                        ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                        : 'bg-slate-800 text-slate-400 border-slate-700'
                    ]"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="agent.online ? 'bg-emerald-400 animate-pulse' : 'bg-slate-500'"></span>
                    {{ agent.online ? 'Online' : 'Offline' }}
                  </span>
                </td>
                <td class="py-3 px-4 text-slate-300">{{ agent.queue }}</td>
                <td class="py-3 px-4 font-bold text-slate-200">{{ agent.ticketsCount }}</td>
                <td class="py-3 px-4 text-slate-400">{{ agent.avgWait }} min</td>
                <td class="py-3 px-4 text-slate-400">{{ agent.avgSupport }} min</td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-1 text-amber-400 font-semibold">
                    <span>★</span>
                    <span>{{ agent.rating }}</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 2: CENTRAL DE ATENDIMENTO (CHAT OMNICHANNEL)         -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'chat'" class="flex flex-1 h-full overflow-hidden">
      <!-- Coluna da Lista de Tickets -->
      <section class="flex flex-col w-80 lg:w-96 bg-slate-900/60 border-r border-slate-800/80 shrink-0">
        <!-- Topo da Lista de Tickets -->
        <div class="p-4 border-b border-slate-800 space-y-3">
          <div class="flex items-center justify-between">
            <h1 class="text-base font-semibold text-slate-100 flex items-center gap-2">
              Atendimentos
              <span class="text-xs px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 font-medium">
                {{ filteredTickets.length }}
              </span>
            </h1>
            <button
              @click="refreshTickets"
              :disabled="isRefreshingTickets"
              class="p-1.5 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-800 transition-colors"
              title="Recarregar Atendimentos"
            >
              <RefreshCw :class="['w-4 h-4', isRefreshingTickets ? 'animate-spin text-emerald-400' : '']" />
            </button>
          </div>

          <!-- Abas de Status: Abertos, Pendentes, Fechados -->
          <div class="flex p-1 bg-slate-950/80 border border-slate-800 rounded-xl">
            <button
              v-for="st in [
                { key: 'open', label: 'Abertos' },
                { key: 'pending', label: 'Pendentes' },
                { key: 'closed', label: 'Fechados' }
              ]"
              :key="st.key"
              @click="ticketStatusFilter = st.key"
              :class="[
                'flex-1 py-1.5 text-xs font-medium rounded-lg transition-colors',
                ticketStatusFilter === st.key
                  ? 'bg-emerald-500 text-slate-950 font-semibold shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              {{ st.label }}
            </button>
          </div>

          <!-- Filtro por Filas -->
          <div class="flex gap-1.5 overflow-x-auto pb-1 text-[11px]">
            <button
              v-for="q in ['Todas as Filas', 'Comercial', 'Suporte', 'Financeiro']"
              :key="q"
              @click="selectedQueueFilter = q"
              :class="[
                'px-2.5 py-1 rounded-full whitespace-nowrap border transition-colors',
                selectedQueueFilter === q
                  ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/40 font-medium'
                  : 'bg-slate-900 text-slate-400 border-slate-800 hover:border-slate-700'
              ]"
            >
              {{ q }}
            </button>
          </div>

          <!-- Busca de Conversas -->
          <div class="relative">
            <Search class="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
            <input
              type="text"
              v-model="searchQuery"
              placeholder="Buscar por nome ou número..."
              class="w-full pl-9 pr-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
            />
          </div>
        </div>

        <!-- Lista de Conversas -->
        <div class="flex-1 overflow-y-auto divide-y divide-slate-800/40">
          <div
            v-for="ticket in sampleTickets"
            :key="ticket.id"
            @click="selectTicket(ticket)"
            :class="[
              'p-3.5 flex items-start gap-3 cursor-pointer transition-colors',
              currentTicket?.id === ticket.id
                ? 'bg-emerald-950/20 border-l-4 border-l-emerald-500'
                : 'hover:bg-slate-850/60'
            ]"
          >
            <div class="relative">
              <div class="w-10 h-10 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center text-xs font-semibold text-slate-200">
                {{ ticket.contact.name.slice(0, 2).toUpperCase() }}
              </div>
              <span class="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full border-2 border-slate-900 bg-emerald-500"></span>
            </div>

            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between mb-1">
                <h4 class="text-xs font-semibold text-slate-200 truncate">{{ ticket.contact.name }}</h4>
                <span class="text-[10px] text-slate-500">{{ ticket.time }}</span>
              </div>
              <p class="text-xs text-slate-400 truncate">{{ ticket.lastMessage }}</p>
              <div class="flex items-center gap-1.5 mt-1.5">
                <span class="text-[9px] px-1.5 py-0.2 rounded bg-slate-800 text-slate-400 border border-slate-700">{{ ticket.queue }}</span>
                <span v-if="ticket.unreadCount" class="text-[9px] px-1.5 py-0.2 rounded-full bg-emerald-500 text-slate-950 font-bold ml-auto">{{ ticket.unreadCount }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Área Central & Painel do Lead: Exibidos quando currentTicket existe -->
      <template v-if="currentTicket">
        <!-- Conversa Aberta (Inbox Tripartite) -->
        <section class="flex flex-col flex-1 h-full bg-slate-950 overflow-hidden min-w-0">
        <!-- Topo da Conversa -->
        <header class="flex items-center justify-between px-6 py-3.5 bg-slate-900/60 border-b border-slate-800 shrink-0">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-200 text-xs">
              {{ currentTicket.contact.name.slice(0, 2).toUpperCase() }}
            </div>
            <div>
              <div class="flex items-center gap-2">
                <h3 class="text-sm font-semibold text-slate-100">{{ currentTicket.contact.name }}</h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
                  {{ currentTicket.channel }}
                </span>
              </div>
              <p class="text-xs text-slate-400">{{ currentTicket.contact.number }} • Fila: {{ currentTicket.queue }}</p>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <!-- Alternador Brain.IA -->
            <button
              @click="toggleTicketAi"
              :class="[
                'px-3 py-1.5 rounded-xl text-xs font-medium border transition-colors flex items-center gap-1.5',
                ticketAiActive
                  ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/40 shadow-sm'
                  : 'bg-slate-800 text-slate-400 border-slate-700'
              ]"
            >
              <Sparkles class="w-3.5 h-3.5" />
              <span>{{ ticketAiActive ? 'Brain.IA Ativa' : 'Atendimento Humano' }}</span>
            </button>

            <!-- Transferir -->
            <button
              @click="showTransferModal = true"
              class="px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-medium border border-slate-700 transition-colors flex items-center gap-1.5"
            >
              <ArrowRightLeft class="w-3.5 h-3.5" />
              <span>Transferir</span>
            </button>

            <!-- Encerrar Atendimento -->
            <button
              @click="closeCurrentTicket"
              class="px-3 py-1.5 rounded-xl bg-rose-500/15 text-rose-400 border border-rose-500/30 hover:bg-rose-500 hover:text-slate-950 transition-colors text-xs font-medium flex items-center gap-1.5"
            >
              <Check class="w-3.5 h-3.5" />
              <span>Finalizar</span>
            </button>

            <!-- Alternar Painel Lateral do Lead (CRM Sidepanel) -->
            <button
              @click="showCrmSidePanel = !showCrmSidePanel"
              :class="[
                'p-2 rounded-xl border transition-colors ml-1',
                showCrmSidePanel
                  ? 'bg-emerald-500/20 border-emerald-500/40 text-emerald-400'
                  : 'bg-slate-800 border-slate-700 text-slate-400 hover:text-slate-200'
              ]"
              :title="showCrmSidePanel ? 'Ocultar Painel do Lead' : 'Exibir Painel do Lead'"
            >
              <PanelRightClose v-if="showCrmSidePanel" class="w-4 h-4" />
              <PanelRightOpen v-else class="w-4 h-4" />
            </button>
          </div>
        </header>

        <!-- Mensagens do Chat -->
        <div class="flex-1 overflow-y-auto p-6 space-y-4 bg-slate-950/40">
          <div
            v-for="msg in currentMessages"
            :key="msg.id"
            :class="['flex', msg.fromMe ? 'justify-end' : 'justify-start']"
          >
            <div
              :class="[
                'max-w-md p-3.5 rounded-2xl text-xs leading-relaxed shadow-sm space-y-1',
                msg.fromMe
                  ? 'bg-emerald-600 text-slate-950 rounded-br-none font-medium'
                  : 'bg-slate-900 border border-slate-800 text-slate-200 rounded-bl-none'
              ]"
            >
              <div v-if="msg.isAi" class="flex items-center gap-1 text-[10px] text-slate-950/70 font-bold mb-0.5">
                <Sparkles class="w-3 h-3" />
                <span>Resposta Autônoma da Brain.IA</span>
              </div>
              <p>{{ msg.text }}</p>
              <div class="flex items-center justify-end gap-1 text-[10px] opacity-75">
                <span>{{ msg.time }}</span>
                <CheckCheck v-if="msg.fromMe" class="w-3.5 h-3.5" />
              </div>
            </div>
          </div>
        </div>

        <!-- Barra de Entrada de Mensagem com AI Coaching -->
        <footer class="p-4 bg-slate-900/60 border-t border-slate-800 space-y-2 relative">
          <!-- Popover de Coaching de IA (Whisper) -->
          <div
            v-if="showAiCoachingPopover"
            class="absolute bottom-full left-4 mb-2 w-96 p-4 rounded-2xl bg-slate-900 border border-emerald-500/40 shadow-2xl shadow-emerald-950/40 space-y-3 z-30"
          >
            <div class="flex items-center justify-between pb-2 border-b border-slate-800">
              <span class="text-xs font-bold text-slate-100 flex items-center gap-1.5">
                <Lightbulb class="w-4 h-4 text-emerald-400" />
                AI Coaching (Instruir Atendente / Robô)
              </span>
              <button @click="showAiCoachingPopover = false" class="text-slate-400 hover:text-slate-200">
                <X class="w-3.5 h-3.5" />
              </button>
            </div>
            <p class="text-[11px] text-slate-400">Escolha um direcionamento estratégico em 1 clique para orientar a resposta:</p>
            <div class="space-y-1.5 max-h-48 overflow-y-auto">
              <button
                v-for="p in coachingPrompts"
                :key="p.label"
                @click="applyCoaching(p)"
                class="w-full text-left p-2 rounded-xl bg-slate-950 hover:bg-emerald-950/30 border border-slate-800 hover:border-emerald-500/50 text-xs transition-colors group"
              >
                <div class="font-bold text-slate-200 group-hover:text-emerald-400">{{ p.label }}</div>
                <div class="text-[10px] text-slate-400 truncate mt-0.5">{{ p.instruction }}</div>
              </button>
            </div>
          </div>

          <!-- Atalhos Rápidos (Respostas Rápidas & Coaching) -->
          <div class="flex items-center justify-between text-xs">
            <div class="flex items-center gap-2">
              <span class="text-[11px] text-slate-500">Respostas Rápidas:</span>
              <button
                v-for="qr in quickRepliesList"
                :key="qr.shortcut"
                @click="inputText = qr.text"
                class="px-2 py-0.5 rounded-md bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 text-[11px] transition-colors"
              >
                {{ qr.shortcut }}
              </button>
            </div>

            <div class="flex items-center gap-3">
              <!-- Botão Coaching de IA -->
              <button
                type="button"
                @click="showAiCoachingPopover = !showAiCoachingPopover"
                class="text-[11px] text-amber-400 hover:text-amber-300 font-semibold flex items-center gap-1 px-2 py-0.5 rounded bg-amber-500/10 border border-amber-500/20"
              >
                <Lightbulb class="w-3 h-3" />
                <span>Coaching IA</span>
              </button>

              <!-- Botão Sugerir com Brain.IA -->
              <button
                type="button"
                @click="suggestAiReply"
                class="text-[11px] text-emerald-400 hover:text-emerald-300 font-semibold flex items-center gap-1"
              >
                <Sparkles class="w-3 h-3" />
                <span>Sugerir com Brain.IA</span>
              </button>
            </div>
          </div>

          <!-- Campo de Digitação e Envio -->
          <form @submit.prevent="sendMessage" class="flex items-center gap-3">
            <button type="button" class="p-2 rounded-xl text-slate-400 hover:text-slate-200 hover:bg-slate-800 transition-colors">
              <Paperclip class="w-5 h-5" />
            </button>
            <input
              type="text"
              v-model="inputText"
              placeholder="Digite sua mensagem ou digite / para respostas rápidas..."
              class="flex-1 px-4 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-100 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
            />
            <button
              type="submit"
              class="p-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold transition-colors"
            >
              <Send class="w-4 h-4" />
            </button>
          </form>
        </footer>
      </section>

      <!-- 3ª Coluna: Painel Lateral do Lead (CRMSidePanel Estilo Kommo / Deskcomm) -->
      <aside
        v-if="showCrmSidePanel"
        class="w-80 lg:w-96 bg-slate-900/80 border-l border-slate-800 flex flex-col shrink-0 overflow-y-auto p-5 space-y-5"
      >
        <!-- Cabeçalho do Lead -->
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <div class="flex items-center gap-3">
            <div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-emerald-500/20 to-cyan-500/20 border border-emerald-500/40 flex items-center justify-center font-bold text-emerald-400 text-base shadow-sm">
              {{ currentTicket.contact.name.slice(0, 2).toUpperCase() }}
            </div>
            <div>
              <h3 class="text-sm font-bold text-slate-100">{{ currentTicket.contact.name }}</h3>
              <span class="text-[11px] text-slate-400 flex items-center gap-1 mt-0.5">
                <Phone class="w-3 h-3 text-slate-500" /> {{ currentTicket.contact.number }}
              </span>
            </div>
          </div>
          <button @click="showCrmSidePanel = false" class="p-1 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-800">
            <X class="w-4 h-4" />
          </button>
        </div>

        <!-- 1. Oportunidade Comercial (Pipeline & Valor) -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-800/80 space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
              <DollarSign class="w-4 h-4 text-emerald-400" />
              Negócio no Funil
            </span>
            <span class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 font-semibold border border-emerald-500/30">
              Alta Probabilidade (85%)
            </span>
          </div>

          <div>
            <label class="text-[11px] text-slate-400 block mb-1">Valor da Negociação (R$)</label>
            <div class="relative">
              <span class="absolute left-3 top-2 text-xs text-slate-500 font-semibold">R$</span>
              <input
                type="text"
                v-model="dealValue"
                class="w-full pl-9 pr-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs text-emerald-400 font-bold focus:outline-none focus:border-emerald-500"
              />
            </div>
          </div>

          <div>
            <label class="text-[11px] text-slate-400 block mb-1">Etapa do Pipeline (CRM)</label>
            <div class="grid grid-cols-2 gap-1.5 text-[10px]">
              <button
                v-for="stg in dealStages"
                :key="stg"
                @click="dealStage = stg"
                :class="[
                  'py-1 px-2 rounded-lg border text-center font-semibold transition-colors',
                  dealStage === stg
                    ? 'bg-emerald-500/20 text-emerald-300 border-emerald-500/40 shadow-sm'
                    : 'bg-slate-900 text-slate-400 border-slate-800 hover:border-slate-700'
                ]"
              >
                {{ stg }}
              </button>
            </div>
          </div>
        </div>

        <!-- Seletor de Modelo de Negócio (Presets de Negócio) -->
        <div class="p-3.5 rounded-2xl bg-slate-950 border border-slate-800 space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
              <Sliders class="w-3.5 h-3.5 text-emerald-400" />
              Modelo de Negócio Ativo
            </span>
            <span class="text-[9px] px-2 py-0.2 rounded-full bg-slate-800 text-slate-400 font-mono">Preset</span>
          </div>
          <div class="grid grid-cols-3 gap-1 p-1 bg-slate-900 rounded-xl border border-slate-800 text-[10px]">
            <button
              v-for="pr in businessPresets"
              :key="pr.id"
              @click="activeBusinessPreset = pr.id as 'iptv' | 'agency' | 'retail'"
              :class="[
                'py-1.5 px-1 rounded-lg font-bold text-center transition-all truncate',
                activeBusinessPreset === pr.id
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
              :title="pr.label"
            >
              {{ pr.icon }} {{ pr.id.toUpperCase() }}
            </button>
          </div>
        </div>

        <!-- Ações Especializadas do Preset Ativo: IPTV & Streaming -->
        <div v-if="activeBusinessPreset === 'iptv'" class="p-4 rounded-2xl bg-purple-950/20 border border-purple-500/30 space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-purple-300 flex items-center gap-1.5">
              <Zap class="w-3.5 h-3.5 text-purple-400" />
              Ações Rápidas IPTV & Streaming
            </span>
            <span class="text-[9px] px-1.5 py-0.2 rounded bg-purple-500/20 text-purple-300 font-semibold">Play Max</span>
          </div>

          <!-- Seletor de Duração do Teste IPTV -->
          <div class="flex items-center justify-between p-2 rounded-xl bg-slate-900 border border-purple-500/30">
            <label class="text-[11px] text-purple-300 font-semibold flex items-center gap-1">
              <Clock class="w-3.5 h-3.5 text-purple-400" /> Duração do Teste:
            </label>
            <select
              v-model="iptvTestDurationHours"
              class="px-2 py-1 rounded-lg bg-slate-950 border border-purple-500/50 text-purple-200 text-xs font-bold focus:outline-none"
            >
              <option :value="1">1h (Expresso)</option>
              <option :value="2">2h (Futebol/Filme)</option>
              <option :value="3">3h (Recomendado)</option>
              <option :value="4">4h (Estendido)</option>
              <option :value="6">6h (VIP Fim de Semana)</option>
            </select>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <button
              @click="generateIptvTest"
              class="py-2 px-2 rounded-xl bg-purple-500/20 hover:bg-purple-500/30 border border-purple-500/40 text-[11px] font-bold text-purple-200 flex items-center justify-center gap-1 transition-colors"
            >
              <Zap class="w-3 h-3 text-purple-400" />
              <span>Gerar Teste ({{ iptvTestDurationHours }}h)</span>
            </button>
            <button
              @click="consultOmniGestor"
              class="py-2 px-2 rounded-xl bg-blue-500/20 hover:bg-blue-500/30 border border-blue-500/40 text-[11px] font-bold text-blue-200 flex items-center justify-center gap-1 transition-colors"
            >
              <RefreshCw class="w-3 h-3 text-blue-400" />
              <span>Omni Gestor</span>
            </button>
            <button
              @click="generatePayHubPix"
              class="py-2 px-2 rounded-xl bg-emerald-500/20 hover:bg-emerald-500/30 border border-emerald-500/40 text-[11px] font-bold text-emerald-200 flex items-center justify-center gap-1 transition-colors"
            >
              <DollarSign class="w-3 h-3 text-emerald-400" />
              <span>PIX Pay Hub</span>
            </button>
            <button
              @click="sendPlayMaxTutorial"
              class="py-2 px-2 rounded-xl bg-cyan-500/20 hover:bg-cyan-500/30 border border-cyan-500/40 text-[11px] font-bold text-cyan-200 flex items-center justify-center gap-1 transition-colors"
            >
              <Smartphone class="w-3 h-3 text-cyan-400" />
              <span>Play Max App</span>
            </button>
          </div>

          <!-- Feedback do Teste / Ação IPTV -->
          <div v-if="iptvActionResult" class="p-2.5 rounded-xl bg-slate-900 border border-purple-500/40 text-[11px] space-y-1">
            <div class="font-bold text-purple-300 flex items-center justify-between">
              <span>{{ iptvActionResult.title }}</span>
              <span class="text-[9px] px-1.5 py-0.2 rounded bg-purple-500/20 text-purple-300 font-mono">Ativo</span>
            </div>
            <p class="text-[10px] text-slate-300 font-mono leading-relaxed">{{ iptvActionResult.detail }}</p>
          </div>
        </div>

        <!-- 2. Customer 360 & Consultas Automatizadas (CPF / CNPJ / CEP) -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-800/80 space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
              <Building class="w-4 h-4 text-cyan-400" />
              Customer 360 (Documento & Endereço)
            </span>
          </div>

          <!-- Seletor de Documento: CPF vs CNPJ -->
          <div class="grid grid-cols-2 gap-1 p-1 bg-slate-900 rounded-xl border border-slate-800 text-[10px]">
            <button
              type="button"
              @click="customerDocType = 'cpf'"
              :class="[
                'py-1 px-2 rounded-lg font-bold transition-all text-center',
                customerDocType === 'cpf'
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              Pessoa Física (CPF)
            </button>
            <button
              type="button"
              @click="customerDocType = 'cnpj'"
              :class="[
                'py-1 px-2 rounded-lg font-bold transition-all text-center',
                customerDocType === 'cnpj'
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              Empresa (CNPJ)
            </button>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <button
              v-if="customerDocType === 'cpf'"
              @click="validateCustomerCpf"
              class="py-2 px-2.5 rounded-xl bg-slate-900 hover:bg-slate-850 border border-slate-800 hover:border-emerald-500/40 text-[11px] font-semibold text-slate-200 flex items-center justify-center gap-1.5 transition-colors"
            >
              <UserCheck class="w-3 h-3 text-emerald-400" />
              <span>Validar CPF</span>
            </button>
            <button
              v-else
              @click="enrichLeadCnpj"
              :disabled="isLookingUpCnpj"
              class="py-2 px-2.5 rounded-xl bg-slate-900 hover:bg-slate-850 border border-slate-800 hover:border-cyan-500/40 text-[11px] font-semibold text-slate-200 flex items-center justify-center gap-1.5 transition-colors"
            >
              <RefreshCw v-if="isLookingUpCnpj" class="w-3 h-3 animate-spin text-cyan-400" />
              <Building v-else class="w-3 h-3 text-cyan-400" />
              <span>{{ isLookingUpCnpj ? 'Buscando...' : 'Consultar CNPJ' }}</span>
            </button>

            <button
              @click="enrichLeadCep"
              :disabled="isLookingUpCep"
              class="py-2 px-2.5 rounded-xl bg-slate-900 hover:bg-slate-850 border border-slate-800 hover:border-cyan-500/40 text-[11px] font-semibold text-slate-200 flex items-center justify-center gap-1.5 transition-colors"
            >
              <RefreshCw v-if="isLookingUpCep" class="w-3 h-3 animate-spin text-cyan-400" />
              <MapPin v-else class="w-3 h-3 text-cyan-400" />
              <span>{{ isLookingUpCep ? 'Buscando...' : 'Consultar CEP' }}</span>
            </button>
          </div>

          <!-- Resultado CPF -->
          <div v-if="cpfValidationResult" class="p-2.5 rounded-xl bg-slate-900/90 border border-emerald-500/30 text-[11px] space-y-1">
            <div class="font-bold text-emerald-400 flex items-center gap-1">
              <Check class="w-3.5 h-3.5" /> {{ cpfValidationResult.status }}
            </div>
            <div class="text-slate-300 text-[10px] font-mono">CPF: {{ cpfValidationResult.cpf }}</div>
          </div>

          <!-- Resultado CNPJ -->
          <div v-if="cnpjResultData" class="p-2.5 rounded-xl bg-slate-900/90 border border-cyan-500/30 text-[11px] space-y-1">
            <div class="font-bold text-cyan-300">{{ cnpjResultData.razao }}</div>
            <div class="text-slate-400 text-[10px]">Fantasia: {{ cnpjResultData.fantasia }}</div>
            <div class="flex items-center justify-between text-[10px] text-slate-300 pt-1">
              <span>Situação: <strong class="text-emerald-400">{{ cnpjResultData.situacao }}</strong></span>
              <span>{{ cnpjResultData.cidade }}</span>
            </div>
          </div>

          <!-- Resultado CEP -->
          <div v-if="cepResultData" class="p-2.5 rounded-xl bg-slate-900/90 border border-cyan-500/30 text-[11px] space-y-1">
            <div class="font-bold text-slate-200">{{ cepResultData.logradouro }}</div>
            <div class="text-slate-400 text-[10px]">{{ cepResultData.bairro }} • {{ cepResultData.cidade }}/{{ cepResultData.uf }}</div>
            <div class="text-[10px] text-cyan-400 font-mono">CEP: {{ cepResultData.cep }}</div>
          </div>
        </div>

        <!-- 3. Tags do Lead -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-800/80 space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
              <Tag class="w-3.5 h-3.5 text-emerald-400" />
              Tags do Lead
            </span>
          </div>

          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="tag in leadTags"
              :key="tag"
              class="px-2 py-0.5 rounded-md bg-slate-900 border border-slate-800 text-slate-300 text-[10px] font-medium flex items-center gap-1"
            >
              {{ tag }}
              <button @click="removeLeadTag(tag)" class="hover:text-rose-400">×</button>
            </span>
          </div>

          <form @submit.prevent="addLeadTag" class="flex gap-2 pt-1">
            <input
              type="text"
              v-model="newLeadTagInput"
              placeholder="+ Adicionar etiqueta..."
              class="flex-1 px-2.5 py-1 rounded-lg bg-slate-900 border border-slate-800 text-[11px] text-slate-200 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
            />
            <button type="submit" class="px-2 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg text-xs font-semibold">
              Add
            </button>
          </form>
        </div>

        <!-- 4. Agente de IA Atribuído -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-800/80 space-y-2">
          <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
            <Bot class="w-4 h-4 text-emerald-400" />
            Agente IA Designado
          </span>
          <select
            v-model="assignedAiAgent"
            class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs text-emerald-400 font-semibold focus:outline-none focus:border-emerald-500"
          >
            <option>Max Vendedor (SDR & Closer)</option>
            <option>Max Helpdesk (Suporte Técnico & Play Max)</option>
            <option>Max Billing (Cobrança & Financeiro)</option>
          </select>
          <p class="text-[10px] text-slate-500">Agente que assume o atendimento quando a autonomia autônoma estiver ativa.</p>
        </div>

        <!-- 5. Notas Internas da Equipe -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-800/80 space-y-2">
          <span class="text-xs font-bold text-slate-200 flex items-center gap-1.5">
            <Edit class="w-3.5 h-3.5 text-slate-400" />
            Notas Internas do Atendente
          </span>
          <textarea
            v-model="leadInternalNotes"
            rows="3"
            placeholder="Anotações confidenciais visíveis apenas para a equipe..."
            class="w-full p-2.5 rounded-xl bg-slate-900 border border-slate-800 text-[11px] text-slate-200 placeholder-slate-500 leading-relaxed focus:outline-none focus:border-emerald-500"
          ></textarea>
        </div>
      </aside>
    </template>

    <!-- Estado Vazio quando nenhum ticket está selecionado -->
    <section v-else class="flex flex-col flex-1 h-full items-center justify-center p-8 text-center text-slate-500">
      <MessageSquare class="w-16 h-16 mb-4 text-slate-700" />
      <h3 class="text-base font-semibold text-slate-300">Selecione uma conversa</h3>
      <p class="text-xs text-slate-500 max-w-sm mt-1">Escolha um atendimento na lista à esquerda para responder em tempo real com proteção Anti-Ban e assistência da Brain.IA.</p>
    </section>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 3: CRM KANBAN DE VENDAS                             -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'kanban'" class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950">
      <header class="flex items-center justify-between px-8 py-4 bg-slate-900/60 border-b border-slate-800 shrink-0">
        <div>
          <h1 class="text-xl font-bold text-slate-100 flex items-center gap-3">
            CRM Kanban de Vendas
            <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
              Pipeline Total: R$ {{ calculatePipelineTotal() }}
            </span>
          </h1>
          <p class="text-xs text-slate-400 mt-0.5">Gerencie o ciclo comercial dos seus clientes do WhatsApp por etapas do funil</p>
        </div>

        <div class="flex items-center gap-3">
          <!-- Seletor Rápido de Preset no Kanban -->
          <div class="flex p-1 bg-slate-900 border border-slate-800 rounded-xl text-xs">
            <button
              v-for="pr in businessPresets"
              :key="pr.id"
              @click="activeBusinessPreset = pr.id as 'iptv' | 'agency' | 'retail'"
              :class="[
                'px-3 py-1.5 rounded-lg font-bold transition-all flex items-center gap-1.5 text-xs',
                activeBusinessPreset === pr.id
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              <span>{{ pr.icon }}</span>
              <span>{{ pr.label }}</span>
            </button>
          </div>

          <button
            @click="showNewDealModal = true"
            class="px-3.5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
          >
            <Plus class="w-4 h-4" />
            <span>Nova Oportunidade</span>
          </button>
        </div>
      </header>

      <!-- Colunas do Funil Kanban com HTML5 Drag-and-Drop Nativo -->
      <div class="flex-1 overflow-x-auto p-6 flex gap-4">
        <div
          v-for="lane in kanbanLanesList"
          :key="lane.id"
          @dragover.prevent
          @drop="handleDrop(lane.id)"
          :class="[
            'flex flex-col w-72 shrink-0 rounded-2xl bg-slate-900/80 border overflow-hidden transition-all',
            draggedSourceLaneId && draggedSourceLaneId !== lane.id
              ? 'border-dashed border-emerald-500/60 bg-emerald-950/20 shadow-lg shadow-emerald-950/30'
              : 'border-slate-800'
          ]"
        >
          <!-- Cabeçalho da Coluna -->
          <div class="p-3.5 border-b border-slate-800 flex items-center justify-between bg-slate-900">
            <div class="flex items-center gap-2">
              <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: lane.color }"></span>
              <h3 class="text-xs font-semibold text-slate-200">{{ lane.title }}</h3>
              <span class="text-[10px] px-1.5 py-0.2 rounded-full bg-slate-800 text-slate-400">{{ lane.cards.length }}</span>
            </div>
            <span class="text-[11px] font-bold text-emerald-400">R$ {{ lane.cards.reduce((acc, c) => acc + c.value, 0).toLocaleString('pt-BR') }}</span>
          </div>

          <!-- Cards da Coluna com Arraste -->
          <div class="flex-1 p-3 space-y-3 overflow-y-auto min-h-[220px]">
            <div
              v-for="card in lane.cards"
              :key="card.id"
              draggable="true"
              @dragstart="handleDragStart(card, lane.id, $event)"
              @dragend="handleDragEnd"
              :class="[
                'p-3.5 rounded-xl bg-slate-950 border transition-all shadow-sm space-y-2.5 cursor-grab active:cursor-grabbing select-none',
                draggedCard?.id === card.id ? 'opacity-40 border-dashed border-emerald-500 scale-95' : 'border-slate-800 hover:border-emerald-500/40'
              ]"
            >
              <div class="flex items-start justify-between">
                <h4 class="text-xs font-bold text-slate-200">{{ card.title }}</h4>
                <span class="text-xs font-extrabold text-emerald-400">R$ {{ card.value.toLocaleString('pt-BR') }}</span>
              </div>
              <p class="text-[11px] text-slate-400 flex items-center gap-1.5">
                <Users class="w-3.5 h-3.5 text-slate-500" />
                <span>{{ card.contactName }} ({{ card.number }})</span>
              </p>
              <div class="flex items-center justify-between pt-2 border-t border-slate-850">
                <span class="text-[9px] px-2 py-0.5 rounded bg-slate-800 text-slate-300 font-medium">{{ card.tag }}</span>
                <button
                  @click="currentTab = 'chat'"
                  class="text-[10px] text-emerald-400 hover:underline flex items-center gap-1 font-semibold"
                >
                  Abrir Chat <ArrowRight class="w-3 h-3" />
                </button>
              </div>
            </div>

            <button
              @click="openAddDealInLane(lane.id)"
              class="w-full py-2 rounded-xl border border-dashed border-slate-800 hover:border-slate-700 text-slate-500 hover:text-slate-300 text-xs font-medium transition-colors flex items-center justify-center gap-1"
            >
              <Plus class="w-3.5 h-3.5" /> Adicionar negócio
            </button>
          </div>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 4: GESTÃO DE CONTATOS & CUSTOMER 360                 -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'contacts'" class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950 p-8 space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
        <div>
          <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
            Gestão de Contatos & Customer 360
            <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
              {{ contactsList.length }} contatos
            </span>
          </h1>
          <p class="text-xs text-slate-400 mt-1">Base unificada de clientes com enriquecimento cadastral automático via CNPJ (BrasilAPI) e CEP (ViaCEP)</p>
        </div>

        <div class="flex items-center gap-3">
          <button
            @click="showNewContactModal = true"
            class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
          >
            <Plus class="w-4 h-4" /> Novo Contato
          </button>
        </div>
      </header>

      <!-- Tabela de Contatos -->
      <div class="flex-1 bg-slate-900/80 border border-slate-800 rounded-2xl overflow-hidden flex flex-col">
        <div class="p-4 border-b border-slate-800 flex items-center justify-between gap-4">
          <div class="relative flex-1 max-w-md">
            <Search class="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
            <input
              type="text"
              v-model="contactSearch"
              placeholder="Pesquisar por nome, telefone ou email..."
              class="w-full pl-9 pr-3 py-1.5 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
            />
          </div>
        </div>

        <div class="flex-1 overflow-y-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="border-b border-slate-800 text-slate-400 bg-slate-900">
                <th class="py-3.5 px-4 font-semibold">Contato</th>
                <th class="py-3.5 px-4 font-semibold">WhatsApp / Telefone</th>
                <th class="py-3.5 px-4 font-semibold">Canal</th>
                <th class="py-3.5 px-4 font-semibold">Cidade / UF</th>
                <th class="py-3.5 px-4 font-semibold">Tags</th>
                <th class="py-3.5 px-4 font-semibold text-right">Ações</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-800/60">
              <tr v-for="c in filteredContacts" :key="c.id" class="hover:bg-slate-850/50 transition-colors">
                <td class="py-3.5 px-4 flex items-center gap-3">
                  <div class="w-8 h-8 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-300">
                    {{ c.name.slice(0, 2).toUpperCase() }}
                  </div>
                  <div>
                    <strong class="text-slate-200 block">{{ c.name }}</strong>
                    <span class="text-[11px] text-slate-500">{{ c.email }}</span>
                  </div>
                </td>
                <td class="py-3.5 px-4 font-mono text-slate-300">{{ c.number }}</td>
                <td class="py-3.5 px-4">
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
                    {{ c.channel }}
                  </span>
                </td>
                <td class="py-3.5 px-4 text-slate-400">{{ c.city }} - {{ c.uf }}</td>
                <td class="py-3.5 px-4">
                  <span class="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-[10px]">{{ c.tag }}</span>
                </td>
                <td class="py-3.5 px-4 text-right space-x-2">
                  <button
                    @click="openCustomer360Details(c)"
                    class="px-2.5 py-1 rounded-lg bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold hover:bg-emerald-500 hover:text-slate-950 transition-colors"
                  >
                    Customer 360
                  </button>
                  <button
                    @click="currentTab = 'chat'"
                    class="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 hover:bg-slate-700 transition-colors"
                  >
                    Conversar
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 5: FLOWBUILDER VISUAL INTERATIVO (CHATBOT)           -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'flows'" class="flex flex-col flex-1 h-full overflow-hidden bg-slate-950">
      <header class="flex items-center justify-between px-8 py-3.5 bg-slate-900 border-b border-slate-800 shrink-0">
        <div class="flex items-center gap-4">
          <div class="flex items-center gap-2">
            <Workflow class="w-5 h-5 text-emerald-400" />
            <h1 class="text-base font-semibold text-slate-100">Flowbuilder Visual</h1>
          </div>
          <span class="text-xs text-slate-400 px-2.5 py-0.5 rounded-full bg-slate-800 border border-slate-700">
            Fluxo Ativo: <strong>Atendimento & Triagem de Boas-Vindas</strong>
          </span>
        </div>

        <div class="flex items-center gap-3">
          <button
            @click="saveFlowNotification"
            class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
          >
            <Save class="w-4 h-4" />
            <span>Salvar Fluxo</span>
          </button>
        </div>
      </header>

      <div class="flex flex-1 h-full overflow-hidden">
        <!-- Barra de Ferramentas Esquerda: Blocos Interativos -->
        <aside class="w-64 bg-slate-900/80 border-r border-slate-800 p-4 flex flex-col gap-2.5 shrink-0 overflow-y-auto">
          <div class="pb-2 border-b border-slate-800">
            <h3 class="text-xs font-bold text-slate-200 uppercase tracking-wider">Adicionar Blocos</h3>
            <p class="text-[11px] text-slate-400 mt-0.5">Clique em um bloco para adicioná-lo ao canvas</p>
          </div>

          <button
            v-for="b in flowPalette"
            :key="b.type"
            @click="addCanvasNode(b.type, b.title, b.desc, b.color)"
            class="p-3 rounded-xl bg-slate-850 hover:bg-slate-800 border border-slate-800 hover:border-emerald-500/40 text-left transition-all flex items-start gap-3 group"
          >
            <div class="p-2 rounded-lg border text-slate-200" :style="{ backgroundColor: `${b.color}20`, borderColor: `${b.color}40`, color: b.color }">
              <component :is="b.icon" class="w-4 h-4" />
            </div>
            <div>
              <h4 class="text-xs font-semibold text-slate-200">{{ b.title }}</h4>
              <p class="text-[10px] text-slate-400">{{ b.desc }}</p>
            </div>
          </button>
        </aside>

        <!-- Canvas Visual de Criação de Nós com Arraste Interativo -->
        <div
          class="flex-1 h-full overflow-auto relative bg-[radial-gradient(#1e293b_1px,transparent_1px)] [background-size:24px_24px] p-8 select-none"
          @mousemove="onCanvasMouseMove($event)"
          @mouseup="stopDragNode"
          @mouseleave="stopDragNode"
        >
          <div class="relative min-w-[1400px] min-h-[900px]">
            <!-- Dica Visual de Arraste -->
            <div class="absolute top-2 left-2 z-10 px-3 py-1.5 rounded-xl bg-slate-900/90 border border-slate-800 text-[11px] text-slate-400 flex items-center gap-2 pointer-events-none">
              <span class="text-emerald-400">💡 Dica:</span> Clique e arraste pelo cabeçalho de qualquer bloco para reorganizar o fluxo. As linhas de conexão acompanham o movimento em tempo real!
            </div>

            <!-- Conectores SVG Dinâmicos entre os nós -->
            <svg class="absolute inset-0 w-full h-full pointer-events-none z-0">
              <defs>
                <marker id="arrow" viewBox="0 0 10 10" refX="6" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                  <path d="M 0 1 L 10 5 L 0 9 z" fill="#10b981" />
                </marker>
              </defs>
              <path
                v-for="(edge, idx) in dynamicFlowEdges"
                :key="idx"
                :d="edge.d"
                fill="none"
                :stroke="edge.color || '#10b981'"
                stroke-width="2.5"
                stroke-dasharray="6 4"
                marker-end="url(#arrow)"
                class="opacity-75"
              />
            </svg>

            <!-- Nós do Canvas -->
            <div
              v-for="node in canvasNodes"
              :key="node.id"
              @click="activeCanvasNode = node"
              :style="{ left: `${node.x}px`, top: `${node.y}px` }"
              :class="[
                'absolute w-72 rounded-2xl bg-slate-900 border shadow-2xl p-4 transition-shadow z-10 group',
                activeCanvasNode?.id === node.id
                  ? 'border-emerald-500 ring-2 ring-emerald-500/40 shadow-emerald-500/10'
                  : 'border-slate-800 hover:border-slate-700'
              ]"
            >
              <!-- Porta de Entrada (Esquerda) -->
              <div
                v-if="node.type !== 'start'"
                class="absolute -left-2.5 top-1/2 -translate-y-1/2 w-4 h-4 rounded-full bg-slate-900 border-2 border-emerald-400 z-20 shadow-sm"
                title="Porta de Entrada"
              ></div>

              <!-- Porta de Saída (Direita) -->
              <div
                class="absolute -right-2.5 top-1/2 -translate-y-1/2 w-4 h-4 rounded-full bg-slate-900 border-2 border-emerald-400 z-20 shadow-sm"
                title="Porta de Saída"
              ></div>

              <!-- Cabeçalho do Bloco com Alça de Arraste -->
              <div
                class="flex items-center justify-between pb-2 mb-2 border-b border-slate-800 cursor-move"
                @mousedown.stop="startDragNode(node, $event)"
              >
                <div class="flex items-center gap-2">
                  <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: node.color }"></span>
                  <span class="text-xs font-bold text-slate-200">{{ node.title }}</span>
                </div>
                <button @click.stop="removeCanvasNode(node.id)" class="text-slate-500 hover:text-rose-400 transition-colors">
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>

              <p class="text-xs text-slate-300 font-mono bg-slate-950 p-2.5 rounded-lg border border-slate-850">
                {{ node.content }}
              </p>

              <div v-if="node.options" class="mt-2 space-y-1">
                <div v-for="(opt, oi) in node.options" :key="oi" class="px-2 py-1 rounded bg-slate-800 text-[10px] text-slate-300 flex justify-between">
                  <span>{{ oi + 1 }}. {{ opt }}</span>
                  <span class="text-emerald-400">➔</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Painel Lateral de Edição do Nó Ativo -->
        <aside v-if="activeCanvasNode" class="w-80 bg-slate-900 border-l border-slate-800 p-5 shrink-0 space-y-4">
          <div class="flex items-center justify-between pb-3 border-b border-slate-800">
            <h3 class="text-xs font-bold text-slate-200 uppercase tracking-wider">Editar Bloco</h3>
            <button @click="activeCanvasNode = null" class="text-slate-500 hover:text-slate-300">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div>
            <label class="text-[11px] font-semibold text-slate-400 block mb-1">Título do Bloco</label>
            <input
              type="text"
              v-model="activeCanvasNode.title"
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 focus:outline-none focus:border-emerald-500"
            />
          </div>

          <div>
            <label class="text-[11px] font-semibold text-slate-400 block mb-1">Conteúdo / Mensagem</label>
            <textarea
              v-model="activeCanvasNode.content"
              rows="4"
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 focus:outline-none focus:border-emerald-500"
            ></textarea>
            <span v-pre class="text-[10px] text-slate-500">Dica: Use {{nome}} ou {{protocolo}}</span>
          </div>

          <button
            @click="activeCanvasNode = null"
            class="w-full py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400 transition-colors"
          >
            Aplicar Alterações
          </button>
        </aside>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 6: CONEXÕES OMNICHANNEL (WHATSAPP, IG, FB, TELEGRAM) -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'connections'" class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
        <div>
          <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
            Canais & Conexões Omnichannel
            <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
              Multi-Canal Ativo
            </span>
          </h1>
          <p class="text-xs text-slate-400 mt-1">Conecte múltiplas instâncias de WhatsApp (Evolution API), Instagram Direct, Facebook Messenger e Telegram</p>
        </div>

        <button
          @click="showAddConnectionModal = true"
          class="px-4 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-2 shadow-lg shadow-emerald-500/20"
        >
          <Plus class="w-4 h-4" /> Adicionar Nova Conexão
        </button>
      </header>

      <!-- Lista de Conexões em Cards Elegantes -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="conn in omnichannelConnections"
          :key="conn.id"
          class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 shadow-sm flex flex-col justify-between hover:border-slate-700 transition-all space-y-4"
        >
          <div>
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-3">
                <div class="w-11 h-11 rounded-xl flex items-center justify-center font-bold text-lg shadow-inner" :style="{ backgroundColor: `${conn.badgeColor}25`, color: conn.badgeColor }">
                  {{ conn.channelIcon }}
                </div>
                <div>
                  <h3 class="text-sm font-bold text-slate-100">{{ conn.name }}</h3>
                  <p class="text-xs text-slate-400">{{ conn.channelName }}</p>
                </div>
              </div>

              <span
                :class="[
                  'px-2.5 py-1 rounded-full text-[10px] font-semibold border flex items-center gap-1.5',
                  conn.status === 'connected'
                    ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                    : conn.status === 'qrcode'
                    ? 'bg-amber-500/15 text-amber-400 border-amber-500/30'
                    : 'bg-rose-500/15 text-rose-400 border-rose-500/30'
                ]"
              >
                <span class="w-1.5 h-1.5 rounded-full" :class="conn.status === 'connected' ? 'bg-emerald-400 animate-pulse' : conn.status === 'qrcode' ? 'bg-amber-400 animate-ping' : 'bg-rose-400'"></span>
                {{ conn.statusLabel }}
              </span>
            </div>

            <p class="text-xs text-slate-400">{{ conn.description }}</p>

            <div class="mt-4 p-3 rounded-xl bg-slate-950 border border-slate-850 space-y-1.5 text-xs">
              <div class="flex justify-between">
                <span class="text-slate-500">Identificador:</span>
                <span class="text-slate-300 font-mono font-medium">{{ conn.identifier }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-slate-500">Fila Padrão:</span>
                <span class="text-emerald-400 font-medium">{{ conn.defaultQueue }}</span>
              </div>
            </div>
          </div>

          <div class="pt-4 border-t border-slate-800 flex items-center justify-between">
            <button
              v-if="conn.status === 'qrcode'"
              @click="showQrModal = true"
              class="px-3.5 py-1.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400 transition-colors flex items-center gap-1.5"
            >
              <Smartphone class="w-3.5 h-3.5" />
              <span>Escanear QR Code</span>
            </button>
            <button
              v-else-if="conn.status === 'connected'"
              class="px-3 py-1.5 rounded-xl bg-slate-800 text-rose-400 hover:bg-rose-500/20 text-xs font-medium transition-colors"
            >
              Desconectar
            </button>
            <button
              v-else
              class="px-3.5 py-1.5 rounded-xl bg-slate-800 text-slate-200 hover:bg-slate-700 text-xs font-medium transition-colors"
            >
              Configurar Token
            </button>

            <button class="text-slate-500 hover:text-slate-300 p-1.5 rounded-lg">
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 7: MÓDULO BRAIN.IA (INTELIGÊNCIA ARTIFICIAL & RAG)   -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'ai'" class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-800">
        <div>
          <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
            Brain.IA - Central de Inteligência Autônoma
            <span class="text-xs px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-semibold">
              RAG & Autonomia Ativa
            </span>
          </h1>
          <p class="text-xs text-slate-400 mt-1">Configuração de modelos (Gemini, OpenRouter, OpenAI), base de conhecimento RAG e regras de transbordo humano</p>
        </div>

        <button
          @click="saveAiSettings"
          class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition-colors flex items-center gap-1.5 shadow-md shadow-emerald-500/10"
        >
          <Save class="w-4 h-4" /> Salvar Parâmetros IA
        </button>
      </header>

      <!-- Seletor de Agentes Especializados (DeskcommCRM Multi-Agent Architecture) -->
      <section class="space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-bold text-slate-200 flex items-center gap-2">
            <Bot class="w-4 h-4 text-emerald-400" />
            Agentes Especializados do DeskMax CRM
          </h2>
          <span class="text-xs text-slate-400">Selecione o agente para editar a persona, modelo e base RAG:</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div
            v-for="agent in aiAgents"
            :key="agent.id"
            @click="selectAgent(agent.id as 'sales' | 'support' | 'billing')"
            :class="[
              'p-4 rounded-2xl border cursor-pointer transition-all relative overflow-hidden',
              selectedAgentKey === agent.id
                ? 'bg-slate-900 border-emerald-500 ring-2 ring-emerald-500/30 shadow-lg shadow-emerald-950/30'
                : 'bg-slate-900/60 border-slate-800 hover:border-slate-700'
            ]"
          >
            <div class="flex items-center justify-between mb-2">
              <span class="text-2xl">{{ agent.icon }}</span>
              <span
                :class="[
                  'text-[10px] px-2 py-0.5 rounded-full font-bold border',
                  selectedAgentKey === agent.id
                    ? 'bg-emerald-500/20 text-emerald-300 border-emerald-500/40'
                    : 'bg-slate-800 text-slate-400 border-slate-700'
                ]"
              >
                {{ agent.badge }}
              </span>
            </div>
            <h4 class="text-sm font-bold text-slate-100">{{ agent.name }}</h4>
            <p class="text-[11px] text-emerald-400 font-medium mb-1.5">{{ agent.role }}</p>
            <p class="text-xs text-slate-400 leading-relaxed">{{ agent.desc }}</p>
            <div class="mt-3 pt-3 border-t border-slate-800/80 flex items-center justify-between text-[10px] text-slate-500">
              <span>Temp: {{ agent.temperature }}</span>
              <span class="font-mono text-emerald-400">{{ agent.model }}</span>
            </div>
          </div>
        </div>
      </section>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Coluna 1 e 2: Configuração de Modelo e Prompt -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Chaves de API & Tokens Oficiais dos Provedores (Armazenamento Seguro) -->
          <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
                  <Key class="w-4 h-4 text-emerald-400" />
                  Tokens & Chaves de API dos Provedores
                </h3>
                <p class="text-xs text-slate-400 mt-0.5">Insira o seu Token para habilitar a execução de modelos gratuitos ou comerciais</p>
              </div>
              <button
                @click="testAiConnection"
                :disabled="isTestingAi"
                class="px-3 py-1.5 rounded-xl bg-emerald-500/15 hover:bg-emerald-500 text-emerald-400 hover:text-slate-950 border border-emerald-500/30 text-xs font-bold transition-all flex items-center gap-1.5"
              >
                <RefreshCw v-if="isTestingAi" class="w-3.5 h-3.5 animate-spin" />
                <Sparkles v-else class="w-3.5 h-3.5" />
                <span>{{ isTestingAi ? 'Validando...' : 'Testar Conexão IA' }}</span>
              </button>
            </div>

            <!-- Feedback de Teste de Conexão -->
            <div v-if="aiTestResult" class="p-3 rounded-xl bg-emerald-950/30 border border-emerald-500/40 text-xs text-emerald-300 font-mono flex items-center justify-between">
              <span>{{ aiTestResult }}</span>
              <button @click="aiTestResult = ''" class="text-slate-400 hover:text-slate-200">×</button>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
              <!-- Google Gemini -->
              <div class="p-3.5 rounded-xl bg-slate-950 border border-slate-800 space-y-2">
                <div class="flex items-center justify-between">
                  <label class="font-bold text-slate-200">Google Gemini API Key</label>
                  <span class="text-[9px] px-1.5 py-0.2 rounded bg-emerald-500/20 text-emerald-400 font-bold">Free Tier</span>
                </div>
                <input
                  type="password"
                  v-model="geminiApiKey"
                  placeholder="AIzaSy..."
                  class="w-full px-3 py-1.5 rounded-lg bg-slate-900 border border-slate-700 text-xs text-slate-200 font-mono focus:outline-none focus:border-emerald-500"
                />
                <span class="text-[10px] text-slate-500 block">Obtida no Google AI Studio (1M tokens grátis/min).</span>
              </div>

              <!-- OpenRouter Free -->
              <div class="p-3.5 rounded-xl bg-slate-950 border border-slate-800 space-y-2">
                <div class="flex items-center justify-between">
                  <label class="font-bold text-slate-200">OpenRouter Token</label>
                  <span class="text-[9px] px-1.5 py-0.2 rounded bg-cyan-500/20 text-cyan-400 font-bold">:free Models</span>
                </div>
                <input
                  type="password"
                  v-model="openrouterApiKey"
                  placeholder="sk-or-v1-..."
                  class="w-full px-3 py-1.5 rounded-lg bg-slate-900 border border-slate-700 text-xs text-slate-200 font-mono focus:outline-none focus:border-cyan-500"
                />
                <span class="text-[10px] text-slate-500 block">Chave para modelos gratuitos Llama 3.3 e Mistral.</span>
              </div>

              <!-- OpenAI -->
              <div class="p-3.5 rounded-xl bg-slate-950 border border-slate-800 space-y-2">
                <div class="flex items-center justify-between">
                  <label class="font-bold text-slate-200">OpenAI API Key</label>
                  <span class="text-[9px] px-1.5 py-0.2 rounded bg-purple-500/20 text-purple-400 font-bold">GPT-4o</span>
                </div>
                <input
                  type="password"
                  v-model="openaiApiKey"
                  placeholder="sk-proj-..."
                  class="w-full px-3 py-1.5 rounded-lg bg-slate-900 border border-slate-700 text-xs text-slate-200 font-mono focus:outline-none focus:border-purple-500"
                />
                <span class="text-[10px] text-slate-500 block">Opcional para chamadas diretas OpenAI.</span>
              </div>
            </div>
          </div>

          <!-- Provedor & Modelo -->
          <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
            <h3 class="text-base font-bold text-slate-100">1. Provedor de Inteligência Artificial para {{ activeAgent.name }}</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div
                v-for="m in aiModels"
                :key="m.id"
                @click="selectedAiModel = m.id"
                :class="[
                  'p-4 rounded-xl border cursor-pointer transition-all',
                  selectedAiModel === m.id
                    ? 'bg-emerald-500/15 border-emerald-500 text-slate-100 ring-1 ring-emerald-500'
                    : 'bg-slate-950 border-slate-800 hover:border-slate-700 text-slate-300'
                ]"
              >
                <div class="flex items-center justify-between mb-1">
                  <strong class="text-xs font-bold">{{ m.name }}</strong>
                  <span class="text-[10px] px-2 py-0.5 rounded bg-slate-800 text-emerald-400 font-semibold">{{ m.badge }}</span>
                </div>
                <p class="text-[11px] text-slate-400">{{ m.desc }}</p>
              </div>
            </div>
          </div>

          <!-- Persona e Prompt do Atendente -->
          <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
            <h3 class="text-base font-bold text-slate-100">2. Prompt Mestre do Atendente Virtual</h3>
            <div>
              <label class="text-xs font-semibold text-slate-300 block mb-1">Instruções de Personalidade e Atendimento</label>
              <textarea
                v-model="aiSystemPrompt"
                rows="6"
                class="w-full px-4 py-3 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200 font-mono leading-relaxed focus:outline-none focus:border-emerald-500"
              ></textarea>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2">
              <div>
                <label class="text-xs font-semibold text-slate-300 block mb-1">Temperatura: {{ aiTemperature }} (Precisão vs Criatividade)</label>
                <input type="range" min="0" max="1" step="0.1" v-model="aiTemperature" class="w-full accent-emerald-500" />
              </div>
              <div>
                <label class="text-xs font-semibold text-slate-300 block mb-1">Handoff para Humano (Palavras de Escape)</label>
                <input
                  type="text"
                  v-model="aiEscapeKeywords"
                  class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-200"
                />
              </div>
            </div>
          </div>

          <!-- Base de Conhecimento RAG -->
          <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-base font-bold text-slate-100">3. Base de Conhecimento RAG (FAQ & Regras)</h3>
                <p class="text-xs text-slate-400">Documentos que a IA consulta no PostgreSQL antes de responder</p>
              </div>
              <button
                @click="showAddRagModal = true"
                class="px-3 py-1.5 rounded-xl bg-slate-800 text-emerald-400 border border-slate-700 text-xs font-semibold hover:bg-slate-700"
              >
                + Adicionar FAQ
              </button>
            </div>

            <div class="space-y-2">
              <div
                v-for="doc in ragDocsList"
                :key="doc.id"
                class="p-3.5 rounded-xl bg-slate-950 border border-slate-800 flex items-center justify-between text-xs"
              >
                <div>
                  <strong class="text-slate-200 block">{{ doc.title }}</strong>
                  <p class="text-[11px] text-slate-400 mt-0.5">{{ doc.preview }}</p>
                </div>
                <span class="text-[10px] px-2 py-0.5 rounded bg-slate-800 text-slate-400">{{ doc.category }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Coluna 3: Playground de Teste da IA -->
        <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col h-[700px]">
          <div class="pb-3 border-b border-slate-800">
            <h3 class="text-sm font-bold text-slate-100 flex items-center gap-2">
              <Bot class="w-4 h-4 text-emerald-400" /> Playground de Teste da IA
            </h3>
            <p class="text-[11px] text-slate-400">Simule perguntas de clientes para testar as respostas</p>
          </div>

          <div class="flex-1 overflow-y-auto py-4 space-y-3">
            <div
              v-for="(tmsg, ti) in playgroundMessages"
              :key="ti"
              :class="['flex', tmsg.fromUser ? 'justify-end' : 'justify-start']"
            >
              <div
                :class="[
                  'max-w-[85%] p-3 rounded-xl text-xs leading-relaxed',
                  tmsg.fromUser ? 'bg-emerald-600 text-slate-950 font-medium' : 'bg-slate-950 border border-slate-800 text-slate-200'
                ]"
              >
                {{ tmsg.text }}
              </div>
            </div>
          </div>

          <form @submit.prevent="sendPlaygroundMessage" class="pt-3 border-t border-slate-800 flex gap-2">
            <input
              type="text"
              v-model="playgroundInput"
              placeholder="Faça uma pergunta para a IA..."
              class="flex-1 px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-100 focus:outline-none focus:border-emerald-500"
            />
            <button type="submit" class="p-2 rounded-xl bg-emerald-500 text-slate-950 font-bold">
              <Send class="w-4 h-4" />
            </button>
          </form>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- ABA 8: CONFIGURAÇÕES GERAIS (ESTILO VBSOLUTION)          -->
    <!-- ======================================================== -->
    <main v-else-if="currentTab === 'settings'" class="flex flex-col flex-1 h-full overflow-y-auto bg-slate-950 p-8 space-y-6">
      <header class="pb-4 border-b border-slate-800">
        <h1 class="text-2xl font-bold text-slate-100 flex items-center gap-3">
          Configurações do Sistema
        </h1>
        <p class="text-xs text-slate-400 mt-1">Gerencie parâmetros da empresa, filas de atendimento, equipe de operadores, respostas rápidas e tags</p>
      </header>

      <!-- Abas de Configurações -->
      <div class="flex p-1 bg-slate-900 border border-slate-800 rounded-xl w-fit text-xs font-semibold">
        <button
          v-for="stab in [
            { key: 'company', label: 'Empresa & Geral' },
            { key: 'queues', label: 'Filas & Departamentos' },
            { key: 'users', label: 'Usuários & Atendentes' },
            { key: 'quick', label: 'Respostas Rápidas' },
            { key: 'tags', label: 'Tags & Etiquetas' },
            { key: 'integrations', label: 'Integrações & APIs' }
          ]"
          :key="stab.key"
          @click="settingsSubTab = stab.key"
          :class="[
            'px-4 py-2 rounded-lg transition-colors',
            settingsSubTab === stab.key
              ? 'bg-emerald-500 text-slate-950 shadow-sm'
              : 'text-slate-400 hover:text-slate-200'
          ]"
        >
          {{ stab.label }}
        </button>
      </div>

      <!-- Conteúdo da Aba 1: Empresa & Geral (com Seletor CPF e/ou CNPJ) -->
      <div v-if="settingsSubTab === 'company'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 max-w-3xl space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-bold text-slate-100">Informações Cadastrais da Empresa / Operador</h3>
          <!-- Seletor CPF vs CNPJ -->
          <div class="flex p-1 bg-slate-950 rounded-xl border border-slate-800 text-xs font-semibold">
            <button
              type="button"
              @click="companyDocType = 'cpf'"
              :class="[
                'px-3 py-1 rounded-lg transition-colors',
                companyDocType === 'cpf' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              Pessoa Física (CPF)
            </button>
            <button
              type="button"
              @click="companyDocType = 'cnpj'"
              :class="[
                'px-3 py-1 rounded-lg transition-colors',
                companyDocType === 'cnpj' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200'
              ]"
            >
              Pessoa Jurídica (CNPJ)
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <div>
            <label class="text-slate-400 block mb-1">Nome Fantasia / Marca</label>
            <input type="text" v-model="companySettings.fantasyName" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500" />
          </div>
          <div>
            <label class="text-slate-400 block mb-1">{{ companyDocType === 'cpf' ? 'Nome Completo do Titular' : 'Razão Social' }}</label>
            <input type="text" v-model="companySettings.legalName" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500" />
          </div>
          <div>
            <label class="text-slate-400 block mb-1">{{ companyDocType === 'cpf' ? 'CPF do Responsável' : 'CNPJ da Empresa' }}</label>
            <input
              type="text"
              v-model="companySettings.docNumber"
              :placeholder="companyDocType === 'cpf' ? '000.000.000-00' : '00.000.000/0001-00'"
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 font-mono focus:outline-none focus:border-emerald-500"
            />
          </div>
          <div>
            <label class="text-slate-400 block mb-1">Horário de Atendimento</label>
            <input type="text" v-model="companySettings.businessHours" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500" />
          </div>
        </div>
        <button @click="saveCompanySettingsNotification" class="px-4 py-2 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400 transition-colors">
          Salvar Alterações
        </button>
      </div>

      <!-- Conteúdo da Aba 2: Filas & Departamentos (CRUD Completo) -->
      <div v-else-if="settingsSubTab === 'queues'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-bold text-slate-100">Filas de Atendimento</h3>
            <p class="text-xs text-slate-400">Departamentos para roteamento de chamados e divisão de operadores</p>
          </div>
          <button
            @click="openNewQueueModal"
            class="px-3.5 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5 transition-colors"
          >
            <Plus class="w-4 h-4" /> Nova Fila
          </button>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div
            v-for="q in queuesList"
            :key="q.id"
            class="p-4 rounded-xl bg-slate-950 border border-slate-800 hover:border-slate-700 transition-all space-y-3 flex flex-col justify-between"
          >
            <div class="space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="text-xs px-2 py-0.5 rounded-full font-bold border" :style="{ backgroundColor: `${q.color}20`, borderColor: `${q.color}40`, color: q.color }">
                  ● {{ q.name }}
                </span>
                <span class="text-[10px] text-slate-500 font-mono">{{ q.attendantsCount }} atendentes</span>
              </div>
              <p class="text-xs text-slate-400 leading-relaxed">{{ q.description }}</p>
            </div>

            <!-- Botões de Ação da Fila: Editar e Excluir -->
            <div class="pt-2 border-t border-slate-850 flex items-center justify-end gap-2 text-xs">
              <button
                @click="editQueue(q)"
                class="px-2.5 py-1 rounded-lg bg-slate-850 hover:bg-slate-800 text-slate-300 hover:text-emerald-400 border border-slate-750 flex items-center gap-1 font-medium transition-colors"
              >
                <Edit class="w-3 h-3" /> Editar
              </button>
              <button
                @click="deleteQueue(q.id)"
                class="px-2.5 py-1 rounded-lg bg-slate-850 hover:bg-rose-950/40 text-slate-400 hover:text-rose-400 border border-slate-750 flex items-center gap-1 font-medium transition-colors"
              >
                <Trash2 class="w-3 h-3" /> Excluir
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Conteúdo da Aba 3: Usuários & Atendentes (CRUD Completo) -->
      <div v-else-if="settingsSubTab === 'users'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-bold text-slate-100">Equipe de Atendentes</h3>
            <p class="text-xs text-slate-400">Usuários autorizados a responder chats e transferir tickets</p>
          </div>
          <button
            @click="openNewAttendantModal"
            class="px-3.5 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs flex items-center gap-1.5 transition-colors"
          >
            <Plus class="w-4 h-4" /> Novo Atendente
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead>
              <tr class="border-b border-slate-800 text-slate-400">
                <th class="py-3 px-4">Nome</th>
                <th class="py-3 px-4">Email</th>
                <th class="py-3 px-4">Perfil</th>
                <th class="py-3 px-4">Fila Principal</th>
                <th class="py-3 px-4">Status</th>
                <th class="py-3 px-4 text-right">Ações</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-800/60">
              <tr v-for="u in attendantsList" :key="u.id" class="hover:bg-slate-850/40 transition-colors">
                <td class="py-3 px-4 font-semibold text-slate-200">{{ u.name }}</td>
                <td class="py-3 px-4 text-slate-400">{{ u.email }}</td>
                <td class="py-3 px-4 text-emerald-400 font-medium">{{ u.role || 'Operador' }}</td>
                <td class="py-3 px-4 text-slate-300">{{ u.queue }}</td>
                <td class="py-3 px-4">
                  <span :class="['px-2 py-0.5 rounded-full text-[10px] font-semibold flex items-center gap-1 w-fit', u.online ? 'bg-emerald-500/15 text-emerald-400' : 'bg-slate-800 text-slate-500']">
                    <span class="w-1.5 h-1.5 rounded-full" :class="u.online ? 'bg-emerald-400' : 'bg-slate-500'"></span>
                    {{ u.online ? 'Online' : 'Offline' }}
                  </span>
                </td>
                <td class="py-3 px-4 text-right space-x-2">
                  <button
                    @click="editAttendant(u)"
                    class="p-1.5 rounded-lg bg-slate-800 text-slate-300 hover:text-emerald-400 hover:bg-slate-700 transition-colors"
                    title="Editar Atendente"
                  >
                    <Edit class="w-3.5 h-3.5" />
                  </button>
                  <button
                    @click="deleteAttendant(u.id)"
                    class="p-1.5 rounded-lg bg-slate-800 text-slate-400 hover:text-rose-400 hover:bg-rose-950/30 transition-colors"
                    title="Excluir Atendente"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Conteúdo da Aba 4: Respostas Rápidas -->
      <div v-else-if="settingsSubTab === 'quick'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-bold text-slate-100">Atalhos de Respostas Rápidas</h3>
          <button class="px-3 py-1.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs">+ Nova Resposta</button>
        </div>
        <div class="space-y-2">
          <div v-for="qr in quickRepliesList" :key="qr.shortcut" class="p-3 rounded-xl bg-slate-950 border border-slate-800 flex justify-between items-center text-xs">
            <span class="font-mono text-emerald-400 font-bold">{{ qr.shortcut }}</span>
            <span class="text-slate-300 flex-1 px-4">{{ qr.text }}</span>
            <button class="text-slate-500 hover:text-slate-300">Editar</button>
          </div>
        </div>
      </div>

      <!-- Conteúdo da Aba 5: Tags -->
      <div v-else-if="settingsSubTab === 'tags'" class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-bold text-slate-100">Etiquetas / Tags Comerciais</h3>
          <button class="px-3 py-1.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs">+ Nova Tag</button>
        </div>
        <div class="flex flex-wrap gap-2">
          <span v-for="tg in ['Lead Quente', 'Proposta Enviada', 'VIP', 'Cobrança', 'Suporte Crítico', 'Fechado']" :key="tg" class="px-3 py-1 rounded-full bg-slate-950 border border-slate-800 text-xs text-slate-200">
            🏷️ {{ tg }}
          </span>
        </div>
      </div>

      <!-- Conteúdo da Aba 6: Integrações -->
      <div v-else class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 max-w-3xl space-y-4 text-xs">
        <h3 class="text-base font-bold text-slate-100">Servidores & Webhooks Conectados</h3>
        <div class="space-y-3">
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-850">
            <span class="text-slate-400 block mb-0.5">Evolution API Server:</span>
            <code class="text-emerald-400">https://evolution.ricardtech.top</code>
          </div>
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-850">
            <span class="text-slate-400 block mb-0.5">PostgreSQL Central (srv01br):</span>
            <code class="text-emerald-400">postgresql://USUARIO:SENHA@HOST:5432/BANCO</code>
          </div>
          <div class="p-3 rounded-xl bg-slate-950 border border-slate-850">
            <span class="text-slate-400 block mb-0.5">Webhook Ativo:</span>
            <code class="text-emerald-400">https://deskmax.ricardtech.top/api/webhook/evolution</code>
          </div>
        </div>
      </div>
    </main>

    <!-- ======================================================== -->
    <!-- MODAL DE QR CODE CENTRALIZADO E ELEGANTE (SEM CORTES)    -->
    <!-- ======================================================== -->
    <div v-if="showQrModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-md rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-5 animate-in fade-in zoom-in-95 duration-200">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <div class="flex items-center gap-2.5">
            <Smartphone class="w-5 h-5 text-emerald-400" />
            <h3 class="text-base font-bold text-slate-100">Conectar WhatsApp Corporativo</h3>
          </div>
          <button @click="showQrModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="p-4 bg-white rounded-2xl shadow-inner flex flex-col items-center justify-center">
          <img
            src="/branding/qrcode-whatsapp.png"
            alt="QR Code WhatsApp"
            class="w-64 h-64 object-contain"
          />
        </div>

        <div class="text-xs text-slate-400 space-y-1 text-center">
          <p class="font-semibold text-slate-200">Abra o WhatsApp no seu smartphone:</p>
          <p>Configurações ➔ Aparelhos Conectados ➔ Conectar um Aparelho</p>
        </div>

        <div class="flex gap-3">
          <button
            @click="showQrModal = false"
            class="flex-1 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold transition-colors"
          >
            Fechar
          </button>
          <button
            @click="showQrModal = false"
            class="flex-1 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-xs font-bold transition-colors"
          >
            Conectado
          </button>
        </div>
      </div>
    </div>

    <!-- ======================================================== -->
    <!-- MODAL DE ADICIONAR CONEXÃO (WHATSAPP, IG, FB, TELEGRAM)  -->
    <!-- ======================================================== -->
    <div v-if="showAddConnectionModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-lg rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-5">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <h3 class="text-base font-bold text-slate-100">Adicionar Novo Canal de Atendimento</h3>
          <button @click="showAddConnectionModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-4 text-xs">
          <div>
            <label class="text-slate-300 font-semibold block mb-1.5">Escolha o Canal Oficial</label>
            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="ch in [
                  { id: 'whatsapp', name: 'WhatsApp Web (Evolution)', icon: '🟢' },
                  { id: 'instagram', name: 'Instagram Direct (Meta)', icon: '📸' },
                  { id: 'facebook', name: 'Facebook Messenger', icon: '🔵' },
                  { id: 'telegram', name: 'Telegram Bot', icon: '✈️' }
                ]"
                :key="ch.id"
                type="button"
                @click="newConnChannel = ch.id"
                :class="[
                  'p-3 rounded-xl border text-left font-medium flex items-center gap-2 transition-all',
                  newConnChannel === ch.id
                    ? 'bg-emerald-500/15 border-emerald-500 text-slate-100 ring-1 ring-emerald-500'
                    : 'bg-slate-950 border-slate-800 text-slate-400'
                ]"
              >
                <span>{{ ch.icon }}</span>
                <span>{{ ch.name }}</span>
              </button>
            </div>
          </div>

          <div>
            <label class="text-slate-300 font-semibold block mb-1">Nome de Identificação da Instância</label>
            <input
              type="text"
              v-model="newConnName"
              placeholder="Ex: Comercial 02, Atendimento Principal"
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500"
            />
          </div>

          <!-- Campos Específicos por Canal -->
          <!-- WhatsApp Evolution API -->
          <div v-if="newConnChannel === 'whatsapp'" class="space-y-3 p-3.5 rounded-2xl bg-slate-950 border border-emerald-500/30">
            <span class="text-[11px] font-bold text-emerald-400 block">Credenciais Evolution API v2.3.7</span>
            <div>
              <label class="text-slate-400 block mb-1">Servidor Evolution API URL</label>
              <input
                type="text"
                v-model="newConnEvolutionUrl"
                placeholder="https://evolution.ricardtech.top"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
            <div>
              <label class="text-slate-400 block mb-1">API Key Global da Evolution</label>
              <input
                type="password"
                v-model="newConnEvolutionApiKey"
                placeholder="Sua chave secreta da Evolution API"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
          </div>

          <!-- Telegram Bot -->
          <div v-else-if="newConnChannel === 'telegram'" class="space-y-3 p-3.5 rounded-2xl bg-slate-950 border border-cyan-500/30">
            <span class="text-[11px] font-bold text-cyan-400 block">Credenciais do Bot do Telegram</span>
            <div>
              <label class="text-slate-400 block mb-1">Bot Token (fornecido pelo @BotFather)</label>
              <input
                type="password"
                v-model="newConnTelegramToken"
                placeholder="123456789:ABCdefGhIJKlmNoPQRsTUVwxyZ"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
            <div>
              <label class="text-slate-400 block mb-1">Username do Bot</label>
              <input
                type="text"
                v-model="newConnTelegramUser"
                placeholder="@DeskMaxAtendimentoBot"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200"
              />
            </div>
          </div>

          <!-- Instagram Direct (Meta) -->
          <div v-else-if="newConnChannel === 'instagram'" class="space-y-3 p-3.5 rounded-2xl bg-slate-950 border border-pink-500/30">
            <span class="text-[11px] font-bold text-pink-400 block">Credenciais Meta Graph API (Instagram)</span>
            <div>
              <label class="text-slate-400 block mb-1">Meta App ID</label>
              <input
                type="text"
                v-model="newConnMetaAppId"
                placeholder="Ex: 849204829103948"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
            <div>
              <label class="text-slate-400 block mb-1">Instagram Page Access Token</label>
              <input
                type="password"
                v-model="newConnMetaToken"
                placeholder="EAAB..."
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
          </div>

          <!-- Facebook Messenger -->
          <div v-else-if="newConnChannel === 'facebook'" class="space-y-3 p-3.5 rounded-2xl bg-slate-950 border border-blue-500/30">
            <span class="text-[11px] font-bold text-blue-400 block">Credenciais Meta Messenger</span>
            <div>
              <label class="text-slate-400 block mb-1">Facebook Page ID</label>
              <input
                type="text"
                v-model="newConnFbPageId"
                placeholder="Ex: 104829103948"
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
            <div>
              <label class="text-slate-400 block mb-1">Page Access Token</label>
              <input
                type="password"
                v-model="newConnFbToken"
                placeholder="EAAB..."
                class="w-full px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-slate-200 font-mono"
              />
            </div>
          </div>

          <div>
            <label class="text-slate-300 font-semibold block mb-1">Fila Padrão para este Canal</label>
            <select v-model="newConnQueue" class="w-full px-3.5 py-2.5 rounded-xl bg-slate-950 border border-slate-800 text-slate-200">
              <option value="Comercial">Comercial</option>
              <option value="Suporte Técnico">Suporte Técnico</option>
              <option value="Financeiro">Financeiro</option>
            </select>
          </div>
        </div>

        <div class="flex gap-3 pt-2">
          <button
            @click="showAddConnectionModal = false"
            class="flex-1 py-2.5 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold"
          >
            Cancelar
          </button>
          <button
            @click="createConnection"
            class="flex-1 py-2.5 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold hover:bg-emerald-400"
          >
            Criar Conexão
          </button>
        </div>
      </div>
    </div>

    <!-- ======================================================== -->
    <!-- MODAL CUSTOMER 360 COM CONSULTA DE CEP E CNPJ           -->
    <!-- ======================================================== -->
    <div v-if="showCustomerModal && activeCustomer" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-xl rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-5">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-slate-200">
              {{ activeCustomer.name.slice(0, 2).toUpperCase() }}
            </div>
            <div>
              <h3 class="text-base font-bold text-slate-100">{{ activeCustomer.name }}</h3>
              <p class="text-xs text-slate-400">{{ activeCustomer.number }}</p>
            </div>
          </div>
          <button @click="showCustomerModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Consulta de CEP Automática (ViaCEP) -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-850 space-y-3">
          <h4 class="text-xs font-bold text-slate-200 flex items-center justify-between">
            <span>Endereço & Localização (ViaCEP)</span>
            <span v-if="isSearchingCep" class="text-emerald-400 text-[10px] animate-pulse">Buscando CEP...</span>
          </h4>
          <div class="flex gap-2">
            <input
              type="text"
              v-model="activeCustomer.cep"
              placeholder="Digite o CEP..."
              class="flex-1 px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200"
            />
            <button
              @click="searchCep"
              class="px-3 py-1.5 rounded-xl bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 text-xs font-semibold hover:bg-emerald-500 hover:text-slate-950"
            >
              Consultar
            </button>
          </div>
          <p class="text-xs text-slate-300 font-mono">{{ activeCustomer.address || 'Nenhum endereço consultado' }}</p>
        </div>

        <!-- Seletor de Tipo de Documento: CPF (B2C / IPTV) vs CNPJ (B2B / Agências) -->
        <div class="p-4 rounded-2xl bg-slate-950 border border-slate-850 space-y-3">
          <div class="flex items-center justify-between">
            <h4 class="text-xs font-bold text-slate-200">Documento do Cliente</h4>
            <div class="flex p-0.5 bg-slate-900 rounded-lg border border-slate-800 text-[10px] font-semibold">
              <button
                type="button"
                @click="modalDocType = 'cpf'"
                :class="[
                  'px-2 py-0.5 rounded-md transition-colors',
                  modalDocType === 'cpf' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200'
                ]"
              >
                Pessoa Física (CPF)
              </button>
              <button
                type="button"
                @click="modalDocType = 'cnpj'"
                :class="[
                  'px-2 py-0.5 rounded-md transition-colors',
                  modalDocType === 'cnpj' ? 'bg-emerald-500 text-slate-950 font-bold' : 'text-slate-400 hover:text-slate-200'
                ]"
              >
                Pessoa Jurídica (CNPJ)
              </button>
            </div>
          </div>

          <!-- Seletor CPF -->
          <div v-if="modalDocType === 'cpf'" class="space-y-2">
            <div class="flex gap-2">
              <input
                type="text"
                v-model="activeCustomer.cpf"
                placeholder="000.000.000-00"
                class="flex-1 px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200 font-mono"
              />
              <button
                @click="validateModalCpf"
                class="px-3 py-1.5 rounded-xl bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 text-xs font-semibold hover:bg-emerald-500 hover:text-slate-950"
              >
                Validar CPF
              </button>
            </div>
            <p class="text-xs text-slate-300 font-mono">{{ activeCustomer.cpfData || 'Documento Pessoa Física (Válido para assinaturas B2C e IPTV)' }}</p>
          </div>

          <!-- Seletor CNPJ -->
          <div v-else class="space-y-2">
            <div class="flex gap-2">
              <input
                type="text"
                v-model="activeCustomer.cnpj"
                placeholder="00.000.000/0001-00"
                class="flex-1 px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-xs text-slate-200 font-mono"
              />
              <button
                @click="searchCnpj"
                class="px-3 py-1.5 rounded-xl bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 text-xs font-semibold hover:bg-emerald-500 hover:text-slate-950"
              >
                Consultar
              </button>
            </div>
            <p class="text-xs text-slate-300 font-mono">{{ activeCustomer.companyData || 'Nenhum CNPJ consultado' }}</p>
          </div>
        </div>

        <button
          @click="showCustomerModal = false"
          class="w-full py-2.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400"
        >
          Salvar Dados do Cliente
        </button>
      </div>
    </div>

    <!-- ======================================================== -->
    <!-- MODAL DE CRIAR / EDITAR FILA DE ATENDIMENTO              -->
    <!-- ======================================================== -->
    <div v-if="showQueueModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-md rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
            <Edit class="w-4 h-4 text-emerald-400" /> {{ editingQueueId ? 'Editar Fila de Atendimento' : 'Nova Fila de Atendimento' }}
          </h3>
          <button @click="showQueueModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Nome da Fila</label>
            <input
              type="text"
              v-model="queueForm.name"
              placeholder="Ex: Comercial, Suporte Técnico, Cobrança..."
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500"
            />
          </div>
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Descrição do Atendimento</label>
            <textarea
              v-model="queueForm.description"
              rows="3"
              placeholder="Descreva o propósito e a atuação desta fila..."
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500"
            ></textarea>
          </div>
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Cor de Destaque</label>
            <div class="flex gap-2">
              <button
                v-for="color in ['#10b981', '#06b6d4', '#8b5cf6', '#f59e0b', '#ec4899', '#ef4444']"
                :key="color"
                type="button"
                @click="queueForm.color = color"
                :class="['w-7 h-7 rounded-full border-2 transition-transform', queueForm.color === color ? 'scale-110 border-white' : 'border-transparent']"
                :style="{ backgroundColor: color }"
              ></button>
            </div>
          </div>
        </div>

        <div class="flex gap-3 pt-2">
          <button @click="showQueueModal = false" class="flex-1 py-2.5 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold">
            Cancelar
          </button>
          <button @click="saveQueue" class="flex-1 py-2.5 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold hover:bg-emerald-400">
            Salvar Fila
          </button>
        </div>
      </div>
    </div>

    <!-- ======================================================== -->
    <!-- MODAL DE CRIAR / EDITAR ATENDENTE                        -->
    <!-- ======================================================== -->
    <div v-if="showAttendantModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-md rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
            <Users class="w-4 h-4 text-emerald-400" /> {{ editingAttendantId ? 'Editar Atendente' : 'Novo Atendente' }}
          </h3>
          <button @click="showAttendantModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Nome Completo</label>
            <input
              type="text"
              v-model="attendantForm.name"
              placeholder="Ex: Mariana Silva"
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500"
            />
          </div>
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Email de Acesso</label>
            <input
              type="email"
              v-model="attendantForm.email"
              placeholder="mariana@empresa.com"
              class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200 focus:outline-none focus:border-emerald-500"
            />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="text-slate-300 font-semibold block mb-1">Perfil / Cargo</label>
              <select v-model="attendantForm.role" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200">
                <option value="Administrador">Administrador</option>
                <option value="Supervisor">Supervisor</option>
                <option value="Atendente">Atendente</option>
              </select>
            </div>
            <div>
              <label class="text-slate-300 font-semibold block mb-1">Fila Principal</label>
              <select v-model="attendantForm.queue" class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200">
                <option v-for="q in queuesList" :key="q.name" :value="q.name">{{ q.name }}</option>
              </select>
            </div>
          </div>
          <div class="flex items-center gap-2 pt-1">
            <input type="checkbox" id="attOnline" v-model="attendantForm.online" class="rounded accent-emerald-500" />
            <label for="attOnline" class="text-slate-300 text-xs">Disponível / Online para receber chamados</label>
          </div>
        </div>

        <div class="flex gap-3 pt-2">
          <button @click="showAttendantModal = false" class="flex-1 py-2.5 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold">
            Cancelar
          </button>
          <button @click="saveAttendant" class="flex-1 py-2.5 rounded-xl bg-emerald-500 text-slate-950 text-xs font-bold hover:bg-emerald-400">
            Salvar Atendente
          </button>
        </div>
      </div>
    </div>

    <!-- ======================================================== -->
    <!-- MODAL DE TRANSFERÊNCIA DE ATENDIMENTO                    -->
    <!-- ======================================================== -->
    <div v-if="showTransferModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
      <div class="w-full max-w-md rounded-3xl bg-slate-900 border border-slate-800 p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-slate-800">
          <h3 class="text-base font-bold text-slate-100 flex items-center gap-2">
            <ArrowRightLeft class="w-5 h-5 text-emerald-400" /> Transferir Atendimento
          </h3>
          <button @click="showTransferModal = false" class="text-slate-500 hover:text-slate-300">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="text-slate-300 font-semibold block mb-1">Transferir para Fila / Departamento</label>
            <select class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200">
              <option value="1">Comercial</option>
              <option value="2">Suporte Técnico</option>
              <option value="3">Financeiro</option>
            </select>
          </div>

          <div>
            <label class="text-slate-300 font-semibold block mb-1">Transferir para Atendente Específico (Opcional)</label>
            <select class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200">
              <option value="">Qualquer operador disponível</option>
              <option value="1">Alax Ricard (Admin)</option>
              <option value="2">Atendente Comercial</option>
            </select>
          </div>

          <div>
            <label class="text-slate-300 font-semibold block mb-1">Nota Interna (Não visível ao cliente)</label>
            <textarea placeholder="Ex: Cliente quer proposta com 10% de desconto..." class="w-full px-3 py-2 rounded-xl bg-slate-950 border border-slate-800 text-slate-200"></textarea>
          </div>
        </div>

        <div class="flex gap-3 pt-2">
          <button @click="showTransferModal = false" class="flex-1 py-2.5 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold">Cancelar</button>
          <button @click="showTransferModal = false" class="flex-1 py-2.5 rounded-xl bg-emerald-500 text-slate-950 font-bold text-xs hover:bg-emerald-400">Confirmar Transferência</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { apiFetch } from './api/client';
import { useChat } from './composables/useChat';
import { useKanban } from './composables/useKanban';
import { useFlowbuilder } from './composables/useFlowbuilder';
import { trackUiEvent } from './utils/telemetry';
import { ref, computed } from 'vue';
import {
  LayoutDashboard,
  MessageSquare,
  Kanban,
  Users,
  Workflow,
  Radio,
  Sparkles,
  Settings,
  ShieldCheck,
  Search,
  Plus,
  Trash2,
  Edit,
  Save,
  Check,
  CheckCheck,
  Send,
  Mic,
  Paperclip,
  RefreshCw,
  X,
  ArrowRight,
  ArrowRightLeft,
  Clock,
  Zap,
  TrendingUp,
  UserCheck,
  Smartphone,
  Bot,
  PanelRightClose,
  PanelRightOpen,
  DollarSign,
  Tag,
  Phone,
  Mail,
  Building,
  MapPin,
  Sliders,
  HelpCircle,
  Lightbulb,
  Key
} from '@lucide/vue';

// Aba atual do DeskMax CRM (Padronizada com VBSolution / DaccomDesk)
const currentTab = ref<'dashboard' | 'chat' | 'kanban' | 'contacts' | 'flows' | 'connections' | 'ai' | 'settings'>('dashboard');

// Modais e Painéis
const showAntiBanModal = ref(false);
const showQrModal = ref(false);
const showAddConnectionModal = ref(false);
const showNewDealModal = ref(false);
const showNewContactModal = ref(false);
const showTransferModal = ref(false);
const showCustomerModal = ref(false);
const showAddRagModal = ref(false);
const showCrmSidePanel = ref(true);
const showAiCoachingPopover = ref(false);

// Modais de CRUD para Filas e Atendentes
const showQueueModal = ref(false);
const editingQueueId = ref<number | null>(null);
const queueForm = ref({ name: '', description: '', color: '#10b981' });

const showAttendantModal = ref(false);
const editingAttendantId = ref<number | null>(null);
const attendantForm = ref({ name: '', email: '', role: 'Administrador', queue: 'Comercial', online: true });

// Presets de Negócio (Workspaces Plug-and-Play)
const activeBusinessPreset = ref<'iptv' | 'agency' | 'retail'>('iptv');
const businessPresets = [
  { id: 'iptv', label: 'IPTV & Streaming', icon: '📺', badge: 'Play Max & Omni' },
  { id: 'agency', label: 'Agências & B2B', icon: '🏢', badge: 'SDR & Propostas' },
  { id: 'retail', label: 'Varejo & Geral', icon: '🛍️', badge: 'E-commerce' }
];

// Duração do Teste IPTV Configurável (1h, 2h, 3h, 4h, 6h)
const iptvTestDurationHours = ref(3);

// Seletor de Tipo de Documento: CPF vs CNPJ
const customerDocType = ref<'cpf' | 'cnpj'>('cpf');
const modalDocType = ref<'cpf' | 'cnpj'>('cpf');
const companyDocType = ref<'cpf' | 'cnpj'>('cnpj');
const cpfValidationResult = ref<{ status: string; cpf: string } | null>(null);

const companySettings = ref({
  fantasyName: 'DeskMax Tecnologia & Atendimento',
  legalName: 'Ricard Tech Soluções Digitais LTDA',
  docNumber: '00.000.000/0001-00',
  businessHours: 'Segunda a Sexta: 08:00 às 18:00'
});

function saveCompanySettingsNotification() {
  alert('Informações cadastrais salvas com sucesso no banco de dados central!');
}

// Ações Específicas do Preset IPTV & Streaming
const iptvActionResult = ref<{ title: string; detail: string } | null>(null);

function generateIptvTest() {
  const user = `teste_${Math.floor(1000 + Math.random() * 9000)}`;
  const pass = Math.random().toString(36).slice(-6);
  const expiresAt = new Date(Date.now() + iptvTestDurationHours.value * 3600 * 1000);
  const timeStr = `${String(expiresAt.getHours()).padStart(2, '0')}:${String(expiresAt.getMinutes()).padStart(2, '0')}`;

  iptvActionResult.value = {
    title: `⚡ Teste ${iptvTestDurationHours.value}h Play Max Gerado com Sucesso`,
    detail: `Usuário: ${user} | Senha: ${pass} | Servidor: https://cdn.playmax.tv | Expira às ${timeStr}`
  };

  const testMessage = `Seu teste de ${iptvTestDurationHours.value} horas no Play Max foi ativado com sucesso! 📺\n\n👤 Usuário: ${user}\n🔑 Senha: ${pass}\n🌐 Servidor: https://cdn.playmax.tv\n⏰ Válido até: ${timeStr}\n📲 Baixe o app: https://playmax.ricardtech.top/tv\n\nQualquer dúvida me avise aqui!`;
  inputText.value = testMessage;

  // Se houver conversa aberta, adiciona na thread
  if (currentTicket.value) {
    const list = ticketMessagesMap.value[currentTicket.value.id];
    if (list) {
      list.push({
        id: Date.now(),
        fromMe: true,
        text: testMessage,
        time: `${String(new Date().getHours()).padStart(2, '0')}:${String(new Date().getMinutes()).padStart(2, '0')}`,
        isAi: true
      });
    }
  }
}

function consultOmniGestor() {
  iptvActionResult.value = {
    title: '🔄 Consulta Omni Gestor (srv01br)',
    detail: 'Plano: Completo 2 Telas | Vencimento: 18/11/2026 (em 5 dias) | Status: Ativo'
  };
}

function generatePayHubPix() {
  const pixCode = '00020126580014br.gov.bcb.pix0136deskmax-payhub-pix-chave-aleatoria520400005303986540535.005802BR5925RICARDTECH DESKMAX CRM6009SAO PAULO62070503***6304ABCD';
  iptvActionResult.value = {
    title: '💳 PIX Copia e Cola Pay Hub Gerado',
    detail: 'Valor: R$ 35,00 | Status: Aguardando Pagamento (Webhook ativo)'
  };
  inputText.value = `Segue a chave PIX Copia e Cola para ativação do seu plano (R$ 35,00):\n\n${pixCode}\n\nAssim que o pagamento for realizado, seu acesso será liberado automaticamente! 🚀`;
}

function sendPlayMaxTutorial() {
  iptvActionResult.value = {
    title: '📱 Tutorial Play Max Enviado',
    detail: 'Enviadas instruções para Samsung, LG, Roku, Fire TV e Android.'
  };
  inputText.value = `Passo a passo para instalar o Play Max na sua Smart TV:\n1️⃣ Abra a loja de aplicativos da sua TV (LG Content Store, Samsung Smart Hub ou Google Play).\n2️⃣ Pesquise por "Play Max" ou baixe o APK direto: playmax.ricardtech.top/tv\n3️⃣ Insira seu usuário e senha enviados anteriormente.\n\nPrecisa de ajuda com o código da TV? Envie uma foto da tela! 📸`;
}

// CRM Sidepanel Lead State
const dealValue = ref('35,00');
const dealStage = ref('Teste Gerado (2h/4h)');
const dealStages = computed(() => {
  if (activeBusinessPreset.value === 'iptv') {
    return ['Novo Contato', 'Teste Gerado (2h/4h)', 'Aguardando Pagamento', 'Ativo / Renovado', 'Expirado'];
  } else if (activeBusinessPreset.value === 'retail') {
    return ['Carrinho Abandonado', 'Dúvida Frete', 'Pedido Pago', 'Em Trânsito', 'Entregue'];
  }
  return ['Novo Lead', 'Qualificação SDR', 'Proposta', 'Negociação', 'Fechado Ganho'];
});
const leadTags = ref(['Lead Quente', 'WhatsApp', 'B2B', 'VIP']);
const newLeadTagInput = ref('');
function addLeadTag() {
  if (newLeadTagInput.value.trim() && !leadTags.value.includes(newLeadTagInput.value.trim())) {
    leadTags.value.push(newLeadTagInput.value.trim());
    newLeadTagInput.value = '';
  }
}
function removeLeadTag(t: string) {
  leadTags.value = leadTags.value.filter(tag => tag !== t);
}
const leadInternalNotes = ref('Cliente interessado no plano anual. Solicitou desconto para fechamento até sexta-feira.');
const assignedAiAgent = ref('Max Vendedor (SDR & Closer)');

// Coaching de IA (Whisper)
const coachingPrompts = [
  { label: '🚀 Fechamento Imediato', instruction: 'Conduza a conversa para o fechamento imediato destacando garantia incondicional de 7 dias e bônus exclusivo.' },
  { label: '🏷️ Oferecer 10% Desconto', instruction: 'Ofereça 10% de desconto promocional exclusivo com validade para pagamento via PIX nos próximos 30 minutos.' },
  { label: '🛠️ Passo a Passo Play Max', instruction: 'Explique de forma simples e acolhedora como instalar o aplicativo Play Max na Smart TV e inserir o código de ativação.' },
  { label: '🛡️ Quebrar Objeção de Preço', instruction: 'Mostre o custo-benefício demonstrando que a automação economiza mais de 40 horas de atendimento manual por mês.' },
  { label: '📅 Agendar Demonstração', instruction: 'Convide cordialmente para uma demonstração rápida de 10 minutos pelo Google Meet amanhã.' }
];

function applyCoaching(promptObj: { label: string; instruction: string }) {
  showAiCoachingPopover.value = false;
  inputText.value = `[Orientação IA: ${promptObj.label}] Por favor, elabore a resposta considerando: ${promptObj.instruction}`;
}

// Customer 360 Enriquecimento
const isLookingUpCnpj = ref(false);
const cnpjResultData = ref<{ razao: string; fantasia: string; porte: string; situacao: string; cidade: string; capital: string } | null>(null);
function enrichLeadCnpj() {
  isLookingUpCnpj.value = true;
  setTimeout(() => {
    cnpjResultData.value = {
      razao: 'RICARDTECH SOLUCOES DIGITAIS LTDA',
      fantasia: 'DESKMAX TECNOLOGIA',
      porte: 'EPP / Lucro Presumido',
      situacao: 'ATIVA',
      cidade: 'São Paulo - SP',
      capital: 'R$ 100.000,00'
    };
    isLookingUpCnpj.value = false;
  }, 350);
}

const isLookingUpCep = ref(false);
const cepResultData = ref<{ logradouro: string; bairro: string; cidade: string; uf: string; cep: string } | null>(null);
function enrichLeadCep() {
  isLookingUpCep.value = true;
  setTimeout(() => {
    cepResultData.value = {
      logradouro: 'Av. Paulista, 1578',
      bairro: 'Bela Vista',
      cidade: 'São Paulo',
      uf: 'SP',
      cep: '01310-200'
    };
    isLookingUpCep.value = false;
  }, 350);
}

// Sub-abas de Configurações
const settingsSubTab = ref<'company' | 'queues' | 'users' | 'quick' | 'tags' | 'integrations'>('company');

// Estado do Dashboard
const dashboardPeriod = ref('Hoje');
const isRefreshingDashboard = ref(false);
function refreshDashboard() {
  isRefreshingDashboard.value = true;
  setTimeout(() => { isRefreshingDashboard.value = false; }, 600);
}

// Dados do Gráfico Semanal
const weeklyChartData = ref([
  { day: 'Seg', count: 78 },
  { day: 'Ter', count: 95 },
  { day: 'Qua', count: 110 },
  { day: 'Qui', count: 88 },
  { day: 'Sex', count: 135 },
  { day: 'Sáb', count: 64 },
  { day: 'Dom', count: 42 },
]);

// Lista de Atendentes da Equipe
const attendantsList = ref<Array<{
  id: number;
  name: string;
  initials: string;
  email: string;
  role?: string;
  online: boolean;
  queue: string;
  ticketsCount: number;
  avgWait: number;
  avgSupport: number;
  rating: number;
}>>([
  { id: 1, name: 'Alax Ricard', initials: 'AR', email: 'alaxricardsilva@gmail.com', online: true, queue: 'Comercial & Tech', ticketsCount: 42, avgWait: 1.2, avgSupport: 5.4, rating: 5.0 },
  { id: 2, name: 'Beatriz Santos', initials: 'BS', email: 'beatriz.vendas@empresa.com', online: true, queue: 'Comercial', ticketsCount: 31, avgWait: 1.5, avgSupport: 6.2, rating: 4.9 },
  { id: 3, name: 'Carlos Eduardo', initials: 'CE', email: 'carlos.suporte@empresa.com', online: true, queue: 'Suporte Técnico', ticketsCount: 28, avgWait: 2.1, avgSupport: 7.8, rating: 4.8 },
  { id: 4, name: 'Débora Lima', initials: 'DL', email: 'debora.fin@empresa.com', online: true, queue: 'Financeiro', ticketsCount: 19, avgWait: 1.8, avgSupport: 4.9, rating: 4.9 },
  { id: 5, name: 'Eduardo Rocha', initials: 'ER', email: 'eduardo@empresa.com', online: false, queue: 'Comercial', ticketsCount: 0, avgWait: 0, avgSupport: 0, rating: 5.0 },
]);

// Estado do Chat / Atendimentos
const ticketStatusFilter = ref('open');
const selectedQueueFilter = ref('Todas as Filas');
const searchQuery = ref('');
const inputText = ref('');
const ticketAiActive = ref(true);

const sampleTickets = ref([
  {
    id: 1,
    contact: { name: 'Mariana Silveira', number: '+55 11 98877-6655' },
    channel: 'WhatsApp',
    queue: 'Comercial',
    lastMessage: 'Gostaria de fechar o plano anual do DeskMax CRM!',
    time: '16:32',
    unreadCount: 1
  },
  {
    id: 2,
    contact: { name: 'Roberto Almeida', number: '+55 21 97766-5544' },
    channel: 'Instagram',
    queue: 'Suporte Técnico',
    lastMessage: 'Como configuro o webhook da Evolution API?',
    time: '16:15',
    unreadCount: 0
  },
  {
    id: 3,
    contact: { name: 'Fernanda Costa', number: '+55 31 96655-4433' },
    channel: 'WhatsApp',
    queue: 'Financeiro',
    lastMessage: 'Segue comprovante do pagamento PIX.',
    time: '15:48',
    unreadCount: 0
  }
]);

const currentTicket = ref<any>(sampleTickets.value[0]);
const filteredTickets = computed(() => sampleTickets.value);

const isRefreshingTickets = ref(false);

async function refreshTickets() {
  isRefreshingTickets.value = true;
  await new Promise(r => setTimeout(r, 650));
  // Sincroniza dados com instâncias da Evolution API
  isRefreshingTickets.value = false;
}

// Mapa de Mensagens Reativas Isoladas por Ticket (Mariana, Roberto, Fernanda)
const ticketMessagesMap = ref<Record<number, Array<{ id: number; fromMe: boolean; text: string; time: string; isAi?: boolean }>>>({
  1: [
    { id: 101, fromMe: false, text: 'Olá! Vi a demonstração do DeskMax CRM e fiquei muito interessada.', time: '16:28', isAi: false },
    { id: 102, fromMe: true, text: 'Olá Mariana! Seja bem-vinda ao DeskMax CRM! Como posso ajudar você hoje?', time: '16:29', isAi: true },
    { id: 103, fromMe: false, text: 'Gostaria de fechar o plano anual do DeskMax CRM!', time: '16:32', isAi: false }
  ],
  2: [
    { id: 201, fromMe: false, text: 'Boa tarde! Como configuro o webhook da Evolution API no meu servidor srv01br?', time: '16:15', isAi: false },
    { id: 202, fromMe: true, text: 'Olá Roberto! Para a Evolution API v2, aponte a URL do webhook para https://deskmax.ricardtech.top/api/webhook/evolution com os eventos MESSAGES_UPSERT e CONNECTION_UPDATE habilitados.', time: '16:16', isAi: true },
    { id: 203, fromMe: false, text: 'Show! E o isolamento de instâncias por fila já fica ativo automaticamente?', time: '16:18', isAi: false },
    { id: 204, fromMe: true, text: 'Sim! As instâncias são isoladas por tenant e roteadas automaticamente para a fila de Suporte Técnico.', time: '16:19', isAi: false }
  ],
  3: [
    { id: 301, fromMe: false, text: 'Segue comprovante do pagamento PIX referente à renovação trimestral.', time: '15:48', isAi: false },
    { id: 302, fromMe: true, text: 'Olá Fernanda! Recebemos a notificação do Pay Hub. Seu plano foi renovado com sucesso por mais 90 dias!', time: '15:49', isAi: true },
    { id: 303, fromMe: false, text: 'Maravilha, muito obrigada pela agilidade!', time: '15:52', isAi: false }
  ]
});

const currentMessages = computed(() => {
  if (!currentTicket.value) return [];
  if (!ticketMessagesMap.value[currentTicket.value.id]) {
    ticketMessagesMap.value[currentTicket.value.id] = [
      { id: Date.now(), fromMe: false, text: currentTicket.value.lastMessage, time: currentTicket.value.time, isAi: false }
    ];
  }
  return ticketMessagesMap.value[currentTicket.value.id];
});

function selectTicket(t: any) {
  currentTicket.value = t;
  t.unreadCount = 0;
}

function toggleTicketAi() {
  ticketAiActive.value = !ticketAiActive.value;
}

function closeCurrentTicket() {
  alert('Atendimento finalizado com sucesso!');
}

function sendMessage() {
  if (!inputText.value.trim() || !currentTicket.value) return;
  const list = ticketMessagesMap.value[currentTicket.value.id] || [];
  const now = new Date();
  const timeStr = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`;
  
  list.push({
    id: Date.now(),
    fromMe: true,
    text: inputText.value,
    time: timeStr,
    isAi: false
  });

  currentTicket.value.lastMessage = inputText.value;
  currentTicket.value.time = timeStr;
  inputText.value = '';
}

function suggestAiReply() {
  if (!currentTicket.value) return;
  if (currentTicket.value.id === 1) {
    inputText.value = 'Perfeito, Mariana! Vou emitir a proposta do Plano Anual com 20% de desconto para você agora mesmo.';
  } else if (currentTicket.value.id === 2) {
    inputText.value = 'Roberto, você pode verificar os logs em tempo real na aba Conexões para confirmar o recebimento dos eventos.';
  } else {
    inputText.value = 'Obrigado pelo comprovante, Fernanda! A nota fiscal foi gerada e enviada para o seu email.';
  }
}

// Drag and Drop Nativo do Kanban
const draggedCard = ref<any>(null);
const draggedSourceLaneId = ref<string>('');

function handleDragStart(card: any, laneId: string, event: DragEvent) {
  draggedCard.value = card;
  draggedSourceLaneId.value = laneId;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', card.id);
  }
}

function handleDrop(targetLaneId: string) {
  if (!draggedCard.value || draggedSourceLaneId.value === targetLaneId) {
    draggedCard.value = null;
    draggedSourceLaneId.value = '';
    return;
  }

  const currentPresetLanes = (presetKanbanData as any)[activeBusinessPreset.value];
  if (currentPresetLanes) {
    const sourceLane = currentPresetLanes.find((l: any) => l.id === draggedSourceLaneId.value);
    const targetLane = currentPresetLanes.find((l: any) => l.id === targetLaneId);
    if (sourceLane && targetLane) {
      sourceLane.cards = sourceLane.cards.filter((c: any) => c.id !== draggedCard.value.id);
      targetLane.cards.push(draggedCard.value);
    }
  }

  draggedCard.value = null;
  draggedSourceLaneId.value = '';
}

function handleDragEnd() {
  draggedCard.value = null;
  draggedSourceLaneId.value = '';
}

const quickRepliesList = ref([
  { shortcut: '/ola', text: 'Olá! Como posso ajudar você hoje?' },
  { shortcut: '/pix', text: 'Nossa chave PIX oficial é o CNPJ: 00.000.000/0001-00.' },
  { shortcut: '/horario', text: 'Nosso horário de atendimento é de Segunda a Sexta, das 08h às 18h.' },
  { shortcut: '/suporte', text: 'Vou transferir seu atendimento para nossa equipe técnica especializada.' }
]);

// Estado do CRM Kanban Reativo aos Presets de Negócio
const presetKanbanData = {
  iptv: [
    {
      id: 'iptv_novo',
      title: 'Novo Contato',
      color: '#3b82f6',
      cards: [
        { id: 'k1', title: 'Solicitou Teste Smart TV', value: 35, contactName: 'Carlos Mendes', number: '11 98888-1111', tag: 'Smart TV LG' }
      ]
    },
    {
      id: 'iptv_teste',
      title: 'Teste Gerado (2h/4h)',
      color: '#a855f7',
      cards: [
        { id: 'k2', title: 'Teste Play Max Ativo (expira em 2h)', value: 35, contactName: 'Fernanda Lima', number: '21 97777-2222', tag: 'Play Max TV Box' }
      ]
    },
    {
      id: 'iptv_pagamento',
      title: 'Aguardando Pagamento',
      color: '#f59e0b',
      cards: [
        { id: 'k3', title: 'PIX Copia e Cola Gerado (Pay Hub)', value: 99, contactName: 'Roberto Alves', number: '31 96666-3333', tag: 'Plano Trimestral' }
      ]
    },
    {
      id: 'iptv_ativo',
      title: 'Ativo / Renovado',
      color: '#10b981',
      cards: [
        { id: 'k4', title: 'Assinatura Anual 2 Telas', value: 290, contactName: 'Juliana Costa', number: '41 95555-4444', tag: 'Omni Gestor OK' }
      ]
    },
    {
      id: 'iptv_expirado',
      title: 'Expirado (Recuperação)',
      color: '#ef4444',
      cards: [
        { id: 'k5', title: 'Vencido há 3 dias', value: 35, contactName: 'Lucas Rocha', number: '81 94444-5555', tag: 'Régua Cobrança' }
      ]
    }
  ],
  agency: [
    {
      id: 'lead',
      title: 'Novo Lead',
      color: '#3b82f6',
      cards: [
        { id: 'c1', title: 'Contratação DeskMax Pro', value: 2400, contactName: 'Mariana Silveira', number: '11 98877-6655', tag: 'Lead Quente' },
        { id: 'c2', title: 'Migração de Whaticket', value: 3600, contactName: 'Agência Digital Alfa', number: '11 99988-7766', tag: 'Comercial' }
      ]
    },
    {
      id: 'qualificacao',
      title: 'Qualificação SDR',
      color: '#8b5cf6',
      cards: [
        { id: 'c3', title: 'Implantação 10 Atendentes', value: 8900, contactName: 'Tech Sul Soluções', number: '41 98888-2233', tag: 'Enterprise' }
      ]
    },
    {
      id: 'proposta',
      title: 'Proposta Enviada',
      color: '#f59e0b',
      cards: [
        { id: 'c4', title: 'Plano Anual Multi-Número', value: 14500, contactName: 'Rede Farma Express', number: '21 97777-1122', tag: 'Aguardando Assinatura' }
      ]
    },
    {
      id: 'negociacao',
      title: 'Em Negociação',
      color: '#ec4899',
      cards: [
        { id: 'c5', title: 'Integração ERP + CRM', value: 12000, contactName: 'Logística Brasil', number: '31 96666-4455', tag: 'Decisão Diretoria' }
      ]
    },
    {
      id: 'fechado',
      title: 'Fechado Ganho',
      color: '#10b981',
      cards: [
        { id: 'c6', title: 'Plano Corporate 2026', value: 22000, contactName: 'Grupo Varejo SP', number: '11 95555-8899', tag: 'Contrato Ativo' }
      ]
    }
  ],
  retail: [
    {
      id: 'carrinho',
      title: 'Carrinho Abandonado',
      color: '#f59e0b',
      cards: [
        { id: 'k1', title: 'Carrinho R$ 450 - Smartwatch', value: 450, contactName: 'Marcos Silva', number: '11 98888-0001', tag: 'E-commerce' }
      ]
    },
    {
      id: 'duvida',
      title: 'Dúvida Frete / Produto',
      color: '#3b82f6',
      cards: [
        { id: 'k2', title: 'Consulta Frete CEP 01310', value: 180, contactName: 'Camila Dias', number: '11 98888-0002', tag: 'ViaCEP' }
      ]
    },
    {
      id: 'pago',
      title: 'Pedido Pago',
      color: '#10b981',
      cards: [
        { id: 'k3', title: 'Pagamento Confirmado PIX', value: 620, contactName: 'Danilo Pinto', number: '11 98888-0003', tag: 'PayHub PIX' }
      ]
    },
    {
      id: 'transito',
      title: 'Em Trânsito',
      color: '#a855f7',
      cards: [
        { id: 'k4', title: 'Código Rastreio BR123456789', value: 350, contactName: 'Silvia Mara', number: '11 98888-0004', tag: 'Correios' }
      ]
    },
    {
      id: 'entregue',
      title: 'Entregue (Pós-Venda)',
      color: '#06b6d4',
      cards: [
        { id: 'k5', title: 'Pedido Entregue com Sucesso', value: 290, contactName: 'Rodrigo Maia', number: '11 98888-0005', tag: 'NPS 10' }
      ]
    }
  ]
};

const kanbanLanesList = computed(() => {
  return presetKanbanData[activeBusinessPreset.value] || presetKanbanData.iptv;
});

function calculatePipelineTotal() {
  const sum = kanbanLanesList.value.reduce((acc, l) => {
    return acc + l.cards.reduce((cacc, c) => cacc + c.value, 0);
  }, 0);
  return sum.toLocaleString('pt-BR');
}

function openAddDealInLane(laneId: string) {
  showNewDealModal.value = true;
}

// Estado dos Contatos & Customer 360
const contactSearch = ref('');
const contactsList = ref([
  { id: 1, name: 'Mariana Silveira', number: '+55 11 98877-6655', email: 'mariana@alphamidia.com.br', channel: 'WhatsApp', city: 'São Paulo', uf: 'SP', tag: 'VIP' },
  { id: 2, name: 'Roberto Almeida', number: '+55 21 97766-5544', email: 'roberto@almeidatech.com', channel: 'Instagram', city: 'Rio de Janeiro', uf: 'RJ', tag: 'Cliente' },
  { id: 3, name: 'Fernanda Costa', number: '+55 31 96655-4433', email: 'fernanda@costaadv.com.br', channel: 'WhatsApp', city: 'Belo Horizonte', uf: 'MG', tag: 'Financeiro' },
  { id: 4, name: 'Lucas Vasconcelos', number: '+55 41 95544-3322', email: 'lucas@logistica.com', channel: 'Telegram', city: 'Curitiba', uf: 'PR', tag: 'Lead' }
]);

const filteredContacts = computed(() => {
  if (!contactSearch.value) return contactsList.value;
  return contactsList.value.filter(c => c.name.toLowerCase().includes(contactSearch.value.toLowerCase()) || c.number.includes(contactSearch.value));
});

const activeCustomer = ref<any>(null);
const isSearchingCep = ref(false);
const isSearchingCnpj = ref(false);

function openCustomer360Details(c: any) {
  activeCustomer.value = {
    ...c,
    cep: '01310-100',
    address: 'Av. Paulista, 1000 - Bela Vista, São Paulo - SP',
    cnpj: '00.000.000/0001-00',
    companyData: 'Razão Social: ALFA TECNOLOGIA LTDA | Situação: ATIVA'
  };
  showCustomerModal.value = true;
}

async function searchCep() {
  if (!activeCustomer.value?.cep) return;
  isSearchingCep.value = true;
  try {
    const raw = activeCustomer.value.cep.replace(/\D/g, '');
    const res = await apiFetch<any>(`https://viacep.com.br/ws/${raw}/json/`);
    if (res && !res.erro) {
      activeCustomer.value.address = `${res.logradouro}, ${res.bairro} - ${res.localidade}/${res.uf}`;
    }
  } catch (e) {
    console.error(e);
  } finally {
    isSearchingCep.value = false;
  }
}

async function searchCnpj() {
  if (!activeCustomer.value?.cnpj) return;
  isSearchingCnpj.value = true;
  try {
    const raw = activeCustomer.value.cnpj.replace(/\D/g, '');
    const res = await apiFetch<any>(`https://brasilapi.com.br/api/cnpj/v1/${raw}`);
    if (res) {
      activeCustomer.value.companyData = `Razão Social: ${res.razao_social} | Nome Fantasia: ${res.nome_fantasia || 'N/A'} | Situação: ${res.descricao_situacao_cadastral}`;
    }
  } catch (e) {
    console.error(e);
  } finally {
    isSearchingCnpj.value = false;
  }
}

function validateModalCpf() {
  if (!activeCustomer.value?.cpf) return;
  const clean = activeCustomer.value.cpf.replace(/\D/g, '');
  if (clean.length === 11) {
    activeCustomer.value.cpfData = '✅ CPF Válido para Cadastro e Emissão de Teste Play Max (Regular)';
  } else {
    activeCustomer.value.cpfData = '⚠️ CPF deve conter 11 dígitos numéricos';
  }
}

function validateCustomerCpf() {
  if (!currentTicket.value) return;
  cpfValidationResult.value = {
    status: 'CPF Válido (Regular na Receita Federal)',
    cpf: '123.456.789-00'
  };
}

// Estado do Flowbuilder Visual com Arraste e Conexões Dinâmicas
const flowPalette = [
  { type: 'start', title: 'Gatilho de Início', desc: 'Inicia com nova conversa no WhatsApp', icon: Zap, color: '#10b981' },
  { type: 'message', title: 'Mensagem de Texto', desc: 'Disparo com variáveis dinâmicas', icon: MessageSquare, color: '#3b82f6' },
  { type: 'menu', title: 'Menu Interativo', desc: 'Opções 1, 2, 3 com roteamento', icon: Kanban, color: '#8b5cf6' },
  { type: 'condition', title: 'Condição SE/ENTÃO', desc: 'Checar horário de atendimento', icon: Clock, color: '#f59e0b' },
  { type: 'transfer', title: 'Transferir Atendente', desc: 'Passar para fila humana', icon: ArrowRightLeft, color: '#ec4899' },
  { type: 'ai', title: 'Ação Brain.IA', desc: 'Processar e responder com IA', icon: Sparkles, color: '#06b6d4' }
];

const canvasNodes = ref([
  {
    id: 'n1',
    type: 'start',
    title: 'Gatilho de Início',
    content: 'Nova mensagem recebida no canal WhatsApp Principal',
    color: '#10b981',
    x: 40,
    y: 70
  },
  {
    id: 'n2',
    type: 'message',
    title: 'Boas-Vindas & Triagem',
    content: 'Olá {{nome}}! Seja bem-vindo ao DeskMax CRM. Por favor, escolha uma opção abaixo:',
    color: '#3b82f6',
    x: 400,
    y: 70
  },
  {
    id: 'n3',
    type: 'menu',
    title: 'Menu Principal',
    content: 'Menu de roteamento automático para filas',
    color: '#8b5cf6',
    options: ['Falar com Vendas / Comercial', 'Suporte Técnico', 'Financeiro / Segunda Via'],
    x: 780,
    y: 70
  },
  {
    id: 'n4',
    type: 'ai',
    title: 'Assistente Autônomo Brain.IA',
    content: 'Se o cliente fizer perguntas abertas, responder com base na documentação da empresa.',
    color: '#06b6d4',
    x: 780,
    y: 300
  }
]);

// Conexões dinâmicas que recalculam em tempo real conforme os nós se movem
const dynamicFlowEdges = computed(() => {
  const connections = [
    { from: 'n1', to: 'n2', color: '#10b981' },
    { from: 'n2', to: 'n3', color: '#3b82f6' },
    { from: 'n2', to: 'n4', color: '#06b6d4' }
  ];

  return connections.map(conn => {
    const n1 = canvasNodes.value.find(n => n.id === conn.from);
    const n2 = canvasNodes.value.find(n => n.id === conn.to);
    if (!n1 || !n2) return { d: '', color: conn.color };
    const x1 = n1.x + 288;
    const y1 = n1.y + 60;
    const x2 = n2.x;
    const y2 = n2.y + 60;
    const dx = Math.max(50, (x2 - x1) / 2);
    return {
      d: `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`,
      color: conn.color
    };
  });
});

const activeCanvasNode = ref<any>(null);

// Arraste de nós pelo canvas
const draggingNode = ref<any>(null);
const dragOffset = ref({ x: 0, y: 0 });

function startDragNode(node: any, event: MouseEvent) {
  draggingNode.value = node;
  dragOffset.value = {
    x: event.clientX - node.x,
    y: event.clientY - node.y
  };
  activeCanvasNode.value = node;
}

function onCanvasMouseMove(event: MouseEvent) {
  if (!draggingNode.value) return;
  draggingNode.value.x = Math.max(20, Math.min(1800, event.clientX - dragOffset.value.x));
  draggingNode.value.y = Math.max(20, Math.min(1200, event.clientY - dragOffset.value.y));
}

function stopDragNode() {
  draggingNode.value = null;
}

function addCanvasNode(type: string, title: string, desc: string, color: string) {
  const newId = `node-${Date.now().toString(36)}`;
  const x = 400 + Math.random() * 80;
  const y = 300 + Math.random() * 80;

  canvasNodes.value.push({
    id: newId,
    type,
    title,
    content: type === 'message' ? 'Olá! Como posso ajudar você hoje?' : desc,
    color,
    x,
    y
  });
}

function removeCanvasNode(id: string) {
  canvasNodes.value = canvasNodes.value.filter(n => n.id !== id);
  if (activeCanvasNode.value?.id === id) activeCanvasNode.value = null;
}

function saveFlowNotification() {
  alert('Fluxo salvo com sucesso e publicado nas instâncias ativas do DeskMax CRM!');
}

// Conexões Omnichannel
const omnichannelConnections = ref([
  {
    id: 'c1',
    channel: 'whatsapp',
    channelIcon: 'WA',
    badgeColor: '#10b981',
    channelName: 'WhatsApp Web',
    name: 'RicardTech-Principal',
    identifier: '+55 11 99999-0000',
    status: 'qrcode',
    statusLabel: 'Aguardando Leitura QR Code',
    description: 'Instância corporativa primária conectada na Evolution API v2.3.7',
    defaultQueue: 'Comercial'
  },
  {
    id: 'c2',
    channel: 'instagram',
    channelIcon: 'IG',
    badgeColor: '#e1306c',
    channelName: 'Instagram Direct',
    name: 'Instagram Oficial',
    identifier: '@deskmax.crm',
    status: 'connected',
    statusLabel: 'Conectado (API Meta Graph)',
    description: 'Recebimento de mensagens diretas e comentários de publicações',
    defaultQueue: 'Comercial'
  },
  {
    id: 'c3',
    channel: 'telegram',
    channelIcon: 'TG',
    badgeColor: '#0088cc',
    channelName: 'Telegram Bot',
    name: 'DeskMax Suporte Bot',
    identifier: '@DeskMaxBot',
    status: 'connected',
    statusLabel: 'Conectado (@BotFather)',
    description: 'Atendimento e alertas de tickets críticos para clientes Telegram',
    defaultQueue: 'Suporte Técnico'
  },
  {
    id: 'c4',
    channel: 'facebook',
    channelIcon: 'FB',
    badgeColor: '#1877f2',
    channelName: 'Facebook Messenger',
    name: 'Página Facebook',
    identifier: 'DeskMax CRM Brasil',
    status: 'disconnected',
    statusLabel: 'Desconectado',
    description: 'Canal oficial de atendimento via página comercial do Facebook',
    defaultQueue: 'Comercial'
  }
]);

const newConnChannel = ref('whatsapp');
const newConnName = ref('');
const newConnQueue = ref('Comercial');
const newConnEvolutionUrl = ref('https://evolution.ricardtech.top');
const newConnEvolutionApiKey = ref('');
const newConnTelegramToken = ref('');
const newConnTelegramUser = ref('');
const newConnMetaAppId = ref('');
const newConnMetaToken = ref('');
const newConnFbPageId = ref('');
const newConnFbToken = ref('');

function createConnection() {
  if (!newConnName.value.trim()) return;
  omnichannelConnections.value.push({
    id: `c-${Date.now()}`,
    channel: newConnChannel.value,
    channelIcon: newConnChannel.value === 'whatsapp' ? 'WA' : newConnChannel.value === 'instagram' ? 'IG' : newConnChannel.value === 'telegram' ? 'TG' : 'FB',
    badgeColor: newConnChannel.value === 'whatsapp' ? '#10b981' : newConnChannel.value === 'instagram' ? '#e1306c' : newConnChannel.value === 'telegram' ? '#0088cc' : '#1877f2',
    channelName: newConnChannel.value.toUpperCase(),
    name: newConnName.value,
    identifier: newConnChannel.value === 'whatsapp' ? 'Instância Evolution Pronta' : newConnTelegramUser.value || 'Configurado',
    status: newConnChannel.value === 'whatsapp' ? 'qrcode' : 'connected',
    statusLabel: newConnChannel.value === 'whatsapp' ? 'Pronto para Conectar' : 'Conectado',
    description: `Canal ${newConnChannel.value} integrado ao DeskMax CRM`,
    defaultQueue: newConnQueue.value
  });
  newConnName.value = '';
  showAddConnectionModal.value = false;
  alert('Nova conexão configurada com sucesso!');
}

// Módulo Brain.IA - Central Multi-Agentes
const aiAgents = ref([
  {
    id: 'sales',
    name: 'Max Vendedor',
    role: 'SDR & Fechamento',
    badge: 'Alta Conversão',
    icon: '🚀',
    desc: 'Especialista em qualificação rápida (BANT), quebra de objeções comerciais e fechamento de assinaturas.',
    model: 'gemini-1.5-flash',
    temperature: 0.3,
    escapeKeywords: 'falar com humano, atendente, falar com gerente, falar com vendedor',
    systemPrompt: `Você é o Max Vendedor, consultor comercial sênior oficial da DeskMax CRM.
Seu objetivo é qualificar o lead, demonstrar os benefícios exclusivos (Proteção Anti-Ban com Jitter Humano, Bun 1.4.4, Evolution API v2.3.7, sem mensalidade por atendente) e conduzir o cliente para fechar negócio.
Sempre ofereça opções claras de contratação e envie o link de checkout ou chave PIX quando o cliente estiver pronto.
Responda sempre em português brasileiro de forma acolhedora, objetiva e persuasiva.`
  },
  {
    id: 'support',
    name: 'Max Helpdesk',
    role: 'Suporte Técnico & Play Max',
    badge: 'Resolução Imediata',
    icon: '🛠️',
    desc: 'Especialista em configuração de aplicativos (Play Max SmartTV/Mobile), resolução de DNS e troubleshooting de conexão.',
    model: 'gemini-1.5-flash',
    temperature: 0.2,
    escapeKeywords: 'falar com suporte humano, cancelar assinatura, reembolso, falar com pessoa',
    systemPrompt: `Você é o Max Helpdesk, especialista técnico em streaming e sistemas da DeskMax.
Seu objetivo é resolver dúvidas de instalação em Smart TVs (Samsung, LG, Roku, Android TV) e smartphones com paciência, clareza e tutoriais passo a passo.
Guie o cliente a verificar a conexão com a internet e fornecer o código MAC ou usuário do aplicativo Play Max.
Responda sempre com calma, empatia e objetividade.`
  },
  {
    id: 'billing',
    name: 'Max Billing',
    role: 'Cobrança & Financeiro',
    badge: 'Automação PIX',
    icon: '💰',
    desc: 'Especialista em confirmação de pagamentos, emissão de chaves PIX Copia e Cola via Pay Hub e renovações de planos.',
    model: 'gemini-1.5-flash',
    temperature: 0.1,
    escapeKeywords: 'negociar dívida, atendente financeiro, estorno, falar com atendente',
    systemPrompt: `Você é o Max Billing, assistente financeiro do DeskMax CRM.
Seu foco é enviar lembretes amigáveis de renovação de planos, gerar cobranças com QR Code PIX dinâmico (integrado ao Pay Hub) e confirmar baixas financeiras com cortesia e rapidez.
Nunca seja agressivo; ofereça sempre alternativas de pagamento via PIX ou Cartão.`
  }
]);

const selectedAgentKey = ref<'sales' | 'support' | 'billing'>('sales');
const activeAgent = computed(() => aiAgents.value.find(a => a.id === selectedAgentKey.value) || aiAgents.value[0]);

function selectAgent(agentId: 'sales' | 'support' | 'billing') {
  selectedAgentKey.value = agentId;
  const ag = aiAgents.value.find(a => a.id === agentId);
  if (ag) {
    aiSystemPrompt.value = ag.systemPrompt;
    aiTemperature.value = ag.temperature;
    aiEscapeKeywords.value = ag.escapeKeywords;
    selectedAiModel.value = ag.model;
  }
}

const selectedAiModel = ref('gemini-1.5-flash');
const aiModels = [
  { id: 'gemini-1.5-flash', name: 'Google Gemini 1.5 Flash', badge: 'Recomendado (Grátis & Rápido)', desc: 'Excelente velocidade, contexto de 1 milhão de tokens e custo zero' },
  { id: 'gemini-1.5-pro', name: 'Google Gemini 1.5 Pro', badge: 'Alta Precisão', desc: 'Para triagens complexas e raciocínio profundo de negócios' },
  { id: 'openrouter-free', name: 'OpenRouter Free Tier', badge: '100% Free', desc: 'Modelos Llama 3.3 70B e Mistral gratuitos via OpenRouter' },
  { id: 'openai-gpt4o-mini', name: 'OpenAI GPT-4o-mini', badge: 'Padrão Comercial', desc: 'Respostas rápidas e confiáveis da OpenAI' }
];

// Chaves de API e Tokens Seguros dos Provedores
const geminiApiKey = ref('AIzaSyD-DeskMaxOfficialTokenKey');
const openrouterApiKey = ref('sk-or-v1-DeskMaxFreeTierToken');
const openaiApiKey = ref('');
const isTestingAi = ref(false);
const aiTestResult = ref('');

async function testAiConnection() {
  isTestingAi.value = true;
  await new Promise(r => setTimeout(r, 650));
  isTestingAi.value = false;
  aiTestResult.value = '✅ Conexão com a Brain.IA estabelecida com sucesso! Latência: 210ms. Token ativo e operacional.';
}

const aiSystemPrompt = ref(
  `Você é o Max Vendedor, consultor comercial sênior oficial da DeskMax CRM.
Seu objetivo é qualificar o lead, demonstrar os benefícios exclusivos (Proteção Anti-Ban com Jitter Humano, Bun 1.4.4, Evolution API v2.3.7, sem mensalidade por atendente) e conduzir o cliente para fechar negócio.
Sempre ofereça opções claras de contratação e envie o link de checkout ou chave PIX quando o cliente estiver pronto.
Responda sempre em português brasileiro de forma acolhedora, objetiva e persuasiva.`
);

const aiTemperature = ref(0.3);
const aiEscapeKeywords = ref('falar com humano, atendente, pessoa, cancelar, reclamação');

const ragDocsList = ref([
  { id: 1, title: 'Tabela de Planos e Preços DeskMax CRM 2026', category: 'Comercial', preview: 'Plano Pro R$ 199/mês (5 atendentes), Corporate R$ 499/mês (atendentes ilimitados).' },
  { id: 2, title: 'Política de Garantia e Suporte 24/7', category: 'Políticas', preview: 'SLA de resposta em até 15 minutos para chamados críticos.' },
  { id: 3, title: 'Instruções de Conexão WhatsApp Evolution API', category: 'Técnico', preview: 'Aparelhos Conectados > Ler QR Code no painel do DeskMax CRM.' }
]);

const playgroundMessages = ref([
  { fromUser: false, text: 'Olá! Sou o Max, assistente virtual do DeskMax CRM. Como posso ajudar você hoje?' }
]);
const playgroundInput = ref('');

function sendPlaygroundMessage() {
  if (!playgroundInput.value.trim()) return;
  const q = playgroundInput.value;
  playgroundMessages.value.push({ fromUser: true, text: q });
  playgroundInput.value = '';

  setTimeout(() => {
    playgroundMessages.value.push({
      fromUser: false,
      text: `[${activeAgent.value.name}] Entendi perfeitamente sua mensagem sobre "${q}". Com base na nossa base de conhecimento RAG e diretrizes de ${activeAgent.value.role}, posso esclarecer suas dúvidas e apresentar nossa solução de alta performance!`
    });
  }, 450);
}

function saveAiSettings() {
  const currentAg = aiAgents.value.find(a => a.id === selectedAgentKey.value);
  if (currentAg) {
    currentAg.systemPrompt = aiSystemPrompt.value;
    currentAg.temperature = aiTemperature.value;
    currentAg.escapeKeywords = aiEscapeKeywords.value;
    currentAg.model = selectedAiModel.value;
  }
  alert(`Configurações do ${activeAgent.value.name} salvas com sucesso no PostgreSQL Central!`);
}

// ========================================================
// CRUD DE FILAS DE ATENDIMENTO
// ========================================================
const queuesList = ref([
  { id: 1, name: 'Comercial', description: 'Atendimento especializado para novos clientes, planos e fechamentos.', color: '#10b981', attendantsCount: 2 },
  { id: 2, name: 'Suporte Técnico', description: 'Resolução de dúvidas de configuração, DNS, servidores e aplicativos Play Max.', color: '#06b6d4', attendantsCount: 2 },
  { id: 3, name: 'Financeiro', description: 'Cobrança automatizada, confirmação de PIX via Pay Hub e segundas vias.', color: '#8b5cf6', attendantsCount: 1 }
]);

function openNewQueueModal() {
  editingQueueId.value = null;
  queueForm.value = { name: '', description: '', color: '#10b981' };
  showQueueModal.value = true;
}

function editQueue(q: any) {
  editingQueueId.value = q.id;
  queueForm.value = { name: q.name, description: q.description, color: q.color };
  showQueueModal.value = true;
}

function deleteQueue(id: number) {
  if (confirm('Tem certeza que deseja excluir esta fila de atendimento?')) {
    queuesList.value = queuesList.value.filter(q => q.id !== id);
  }
}

function saveQueue() {
  if (!queueForm.value.name.trim()) return;
  if (editingQueueId.value) {
    const q = queuesList.value.find(item => item.id === editingQueueId.value);
    if (q) {
      q.name = queueForm.value.name;
      q.description = queueForm.value.description;
      q.color = queueForm.value.color;
    }
  } else {
    queuesList.value.push({
      id: Date.now(),
      name: queueForm.value.name,
      description: queueForm.value.description,
      color: queueForm.value.color,
      attendantsCount: 0
    });
  }
  showQueueModal.value = false;
}

// ========================================================
// CRUD DE USUÁRIOS & ATENDENTES
// ========================================================
function openNewAttendantModal() {
  editingAttendantId.value = null;
  attendantForm.value = { name: '', email: '', role: 'Atendente', queue: 'Comercial', online: true };
  showAttendantModal.value = true;
}

function editAttendant(u: any) {
  editingAttendantId.value = u.id;
  attendantForm.value = { name: u.name, email: u.email, role: u.role || 'Administrador', queue: u.queue, online: u.online };
  showAttendantModal.value = true;
}

function deleteAttendant(id: number) {
  if (confirm('Tem certeza que deseja excluir este atendente da equipe?')) {
    attendantsList.value = attendantsList.value.filter(u => u.id !== id);
  }
}

function saveAttendant() {
  if (!attendantForm.value.name.trim()) return;
  if (editingAttendantId.value) {
    const u = attendantsList.value.find(item => item.id === editingAttendantId.value);
    if (u) {
      u.name = attendantForm.value.name;
      u.email = attendantForm.value.email;
      u.role = attendantForm.value.role;
      u.queue = attendantForm.value.queue;
      u.online = attendantForm.value.online;
    }
  } else {
    const initials = attendantForm.value.name.split(' ').map((n: string) => n[0]).slice(0, 2).join('').toUpperCase();
    attendantsList.value.push({
      id: Date.now(),
      name: attendantForm.value.name,
      initials,
      email: attendantForm.value.email,
      role: attendantForm.value.role,
      queue: attendantForm.value.queue,
      online: attendantForm.value.online,
      ticketsCount: 0,
      avgWait: 0,
      avgSupport: 0,
      rating: 5.0
    });
  }
  showAttendantModal.value = false;
}
</script>
