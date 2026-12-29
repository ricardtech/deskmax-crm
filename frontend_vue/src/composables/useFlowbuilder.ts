import { apiFetch } from '../api/client';
import { ref, computed } from 'vue';

export interface FlowNode {
  id: string;
  type: 'start' | 'message' | 'menu' | 'condition' | 'transfer' | 'followup' | 'media';
  position: { x: number; y: number };
  data: {
    label: string;
    text?: string;
    options?: Array<{ id: string; label: string; value: string }>;
    conditionType?: 'business_hours' | 'has_tag' | 'opt_out';
    queueId?: string;
    userId?: string;
    delayMinutes?: number;
    mediaUrl?: string;
    mediaType?: string;
  };
}

export interface FlowEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  label?: string;
}

export interface Flow {
  id: string;
  name: string;
  description: string | null;
  triggerType: string;
  triggerKeywords: string[];
  nodes: FlowNode[];
  edges: FlowEdge[];
  active: boolean;
  createdAt: string;
  updatedAt: string;
}

export function useFlowbuilder() {
  const flows = ref<Flow[]>([]);
  const currentFlow = ref<Flow | null>(null);
  const selectedNode = ref<FlowNode | null>(null);
  const isLoading = ref(false);
  const isSaving = ref(false);
  const saveSuccess = ref(false);

  // Carregar lista de fluxos
  async function fetchFlows() {
    isLoading.value = true;
    try {
      const res = await apiFetch<{ flows: Flow[] }>('/api/flows');
      flows.value = res.flows || [];
      if (flows.value.length > 0 && !currentFlow.value) {
        currentFlow.value = flows.value[0];
      }
    } catch (err) {
      console.error('Erro ao carregar fluxos:', err);
    } finally {
      isLoading.value = false;
    }
  }

  // Selecionar fluxo ativo
  function selectFlow(flow: Flow) {
    currentFlow.value = flow;
    selectedNode.value = null;
  }

  // Adicionar um novo nó ao fluxo atual
  function addNode(type: FlowNode['type']) {
    if (!currentFlow.value) return;

    const newId = `node-${Date.now().toString(36)}`;
    const x = 300 + Math.random() * 80;
    const y = 200 + (currentFlow.value.nodes.length * 70);

    const labels: Record<FlowNode['type'], string> = {
      start: 'Gatilho de Entrada',
      message: 'Mensagem de Texto',
      menu: 'Menu de Opções',
      condition: 'Condição SE/ENTÃO',
      transfer: 'Transferir Atendimento',
      followup: 'Follow-up por Silêncio',
      media: 'Áudio / Mídia Gravada',
    };

    const defaultData: Record<FlowNode['type'], FlowNode['data']> = {
      start: { label: 'Início', text: 'Gatilho de nova conversa' },
      message: { label: 'Mensagem', text: 'Olá! Como posso ajudar você?' },
      menu: {
        label: 'Menu Interativo',
        options: [
          { id: '1', label: 'Opção 1', value: '1' },
          { id: '2', label: 'Opção 2', value: '2' },
        ],
      },
      condition: { label: 'Condição', conditionType: 'business_hours' },
      transfer: { label: 'Transferência', text: 'Transferindo para a fila selecionada' },
      followup: { label: 'Lembrete Automático', delayMinutes: 15, text: 'Ainda está por aí? Podemos continuar seu atendimento?' },
      media: { label: 'Áudio PTT', mediaType: 'audio' },
    };

    const newNode: FlowNode = {
      id: newId,
      type,
      position: { x, y },
      data: defaultData[type] || { label: labels[type] },
    };

    currentFlow.value.nodes.push(newNode);
    selectedNode.value = newNode;
  }

  // Remover nó selecionado
  function removeNode(nodeId: string) {
    if (!currentFlow.value) return;
    currentFlow.value.nodes = currentFlow.value.nodes.filter((n) => n.id !== nodeId);
    currentFlow.value.edges = currentFlow.value.edges.filter(
      (e) => e.source !== nodeId && e.target !== nodeId
    );
    if (selectedNode.value?.id === nodeId) {
      selectedNode.value = null;
    }
  }

  // Conectar dois nós
  function connectNodes(sourceId: string, targetId: string, label?: string) {
    if (!currentFlow.value) return;
    if (sourceId === targetId) return;

    const exists = currentFlow.value.edges.some(
      (e) => e.source === sourceId && e.target === targetId
    );
    if (!exists) {
      currentFlow.value.edges.push({
        id: `edge-${sourceId}-${targetId}`,
        source: sourceId,
        target: targetId,
        label,
      });
    }
  }

  // Salvar fluxo no banco de dados
  async function saveFlow() {
    if (!currentFlow.value || isSaving.value) return;

    isSaving.value = true;
    saveSuccess.value = false;
    try {
      const res = await apiFetch<{ flow: Flow }>(`/api/flows/${currentFlow.value.id}`, {
        method: 'PUT',
        body: {
          name: currentFlow.value.name,
          nodes: currentFlow.value.nodes,
          edges: currentFlow.value.edges,
          triggerKeywords: currentFlow.value.triggerKeywords,
          active: currentFlow.value.active,
        },
      });

      if (res.flow) {
        currentFlow.value = res.flow;
        saveSuccess.value = true;
        setTimeout(() => {
          saveSuccess.value = false;
        }, 3000);
      }
    } catch (err) {
      console.error('Erro ao salvar fluxo:', err);
    } finally {
      isSaving.value = false;
    }
  }

  return {
    flows,
    currentFlow,
    selectedNode,
    isLoading,
    isSaving,
    saveSuccess,
    fetchFlows,
    selectFlow,
    addNode,
    removeNode,
    connectNodes,
    saveFlow,
  };
}
