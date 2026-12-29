import { apiFetch } from '../api/client';
import { ref, onMounted } from 'vue';

export interface KanbanCard {
  id: string;
  laneId: string;
  title: string;
  value: string;
  position: number;
  tags: string[];
  expectedCloseAt: string | null;
  contact: {
    id: string;
    name: string;
    number: string;
  };
  user: {
    id: string;
    name: string;
  } | null;
}

export interface KanbanLane {
  id: string;
  title: string;
  color: string;
  position: number;
  totalValue: number;
  cardsCount: number;
  cards: KanbanCard[];
}

export function useKanban() {
  const lanes = ref<KanbanLane[]>([]);
  const isLoading = ref(false);
  const totalPipelineValue = ref(0);
  const totalDealsCount = ref(0);

  async function fetchKanban() {
    isLoading.value = true;
    try {
      const res = await apiFetch<{ lanes: KanbanLane[] }>('/api/kanban/lanes');
      lanes.value = res.lanes || [];

      totalPipelineValue.value = lanes.value.reduce((acc, l) => acc + (l.totalValue || 0), 0);
      totalDealsCount.value = lanes.value.reduce((acc, l) => acc + (l.cardsCount || 0), 0);
    } catch (err) {
      console.error('Falha ao buscar funil Kanban:', err);
    } finally {
      isLoading.value = false;
    }
  }

  async function moveCard(cardId: string, targetLaneId: string) {
    try {
      await apiFetch(`/api/kanban/cards/${cardId}/move`, {
        method: 'PUT',
        body: { targetLaneId },
      });
      await fetchKanban();
    } catch (err) {
      console.error('Erro ao mover card no Kanban:', err);
    }
  }

  onMounted(() => {
    fetchKanban();
  });

  return {
    lanes,
    isLoading,
    totalPipelineValue,
    totalDealsCount,
    fetchKanban,
    moveCard,
  };
}
