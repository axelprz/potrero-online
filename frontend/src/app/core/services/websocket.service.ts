import { Injectable } from '@angular/core';
import { WSMessage } from '../models/websocket.model';

@Injectable({
  providedIn: 'root'
})
export class WebsocketService {
  private socket!: WebSocket;
  public myId: string | null = null;
  public latestGameState: any = null;

  constructor() {}

  public connect(url: string): void {
    this.socket = new WebSocket(url);

    this.socket.onopen = (event) => {
      console.log('✅ [Red] Conectado a Potrero Online');
    };

    this.socket.onmessage = (event) => {
      try {
        const msg: WSMessage = JSON.parse(event.data);
        
        switch (msg.type) {
          case 'welcome':
            this.myId = msg.payload;
            console.log(`👤 [Identidad] ID asignado: ${this.myId}`);
            break;
            
          case 'gameState':
            this.latestGameState = msg.payload;
            break;
            
          case 'chat':
            console.log(`💬 [Chat]:`, msg.payload);
            break;
            
          default:
            console.log(`📥 [Desconocido] Mensaje completo:`, msg);
        }

      } catch (error) {
        console.warn('⚠️ Error de parseo:', event.data);
      }
    };
  }

  public sendMessage(type: string, payload: any): void {
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      const msg: WSMessage = { type, payload };
      this.socket.send(JSON.stringify(msg));
    }
  }
}