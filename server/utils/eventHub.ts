export type ChatEventType =
  | 'ticket:new'
  | 'ticket:update'
  | 'message:new'
  | 'message:ack'
  | 'instance:status';

export interface ChatServerEvent {
  type: ChatEventType;
  tenantId: string;
  data: Record<string, unknown>;
  timestamp: string;
}

type EventListener = (event: ChatServerEvent) => void;

class ChatEventHub {
  private listeners: Set<EventListener> = new Set();

  public subscribe(listener: EventListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  public emit(type: ChatEventType, tenantId: string, data: Record<string, unknown>) {
    const event: ChatServerEvent = {
      type,
      tenantId,
      data,
      timestamp: new Date().toISOString(),
    };

    for (const listener of this.listeners) {
      try {
        listener(event);
      } catch (err) {
        console.warn('[EventHub] Erro em listener:', err);
      }
    }
  }

  public getSubscriberCount(): number {
    return this.listeners.size;
  }
}

export const eventHub = new ChatEventHub();
