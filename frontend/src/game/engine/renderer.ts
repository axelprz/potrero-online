// frontend/src/game/engine/renderer.ts

export class GameRenderer {
  private ctx: CanvasRenderingContext2D;
  
  // Tamaño matemático del servidor
  private logicalWidth = 1000;
  private logicalHeight = 500;
  
  // Margen visual para que la cámara muestre las afueras de la cancha (donde están las redes)
  private marginX = 40; 
  private marginY = 20;

  private goalTopY = 150;
  private goalBottomY = 350;
  private netDepth = 40;

  constructor(canvas: HTMLCanvasElement) {
    const context = canvas.getContext('2d');
    if (!context) throw new Error('No se pudo inicializar el Canvas 2D');
    this.ctx = context;

    // El Canvas físico es más grande que la cancha lógica
    canvas.width = this.logicalWidth + (this.marginX * 2);
    canvas.height = this.logicalHeight + (this.marginY * 2);
  }

  public render(gameState: any, myPlayerId: string | null): void {
    if (!gameState) return;

    // 1. Limpiamos TODA la pantalla física
    this.ctx.fillStyle = '#0f1115'; // Fondo base ultra oscuro
    this.ctx.fillRect(0, 0, this.ctx.canvas.width, this.ctx.canvas.height);

    // 2. MAGIA DE CÁMARA: Desplazamos el punto (0,0) hacia adentro.
    // Esto alinea la matemática de Go con nuestro lienzo.
    this.ctx.save(); 
    this.ctx.translate(this.marginX, this.marginY); 

    this.drawPitch();
    this.drawGoals();
    this.drawEntities(gameState, myPlayerId);

    // 3. Restauramos la cámara
    this.ctx.restore(); 
  }

  private drawPitch(): void {
    // Dibujamos el césped solo en el tamaño lógico (1000x500)
    const bgGradient = this.ctx.createRadialGradient(
      this.logicalWidth / 2, this.logicalHeight / 2, 50,
      this.logicalWidth / 2, this.logicalHeight / 2, 600
    );
    bgGradient.addColorStop(0, '#232931'); 
    bgGradient.addColorStop(1, '#15181d'); 
    
    this.ctx.fillStyle = bgGradient;
    this.ctx.fillRect(0, 0, this.logicalWidth, this.logicalHeight);

    // Bordes de la cancha (Líneas blancas/cian)
    this.ctx.strokeStyle = 'rgba(77, 248, 255, 0.3)'; 
    this.ctx.lineWidth = 3;
    this.ctx.strokeRect(0, 0, this.logicalWidth, this.logicalHeight);

    // Línea de Medio Campo
    this.ctx.beginPath();
    this.ctx.moveTo(this.logicalWidth / 2, 0);
    this.ctx.lineTo(this.logicalWidth / 2, this.logicalHeight);
    this.ctx.stroke();

    // Círculo Central
    this.ctx.beginPath();
    this.ctx.arc(this.logicalWidth / 2, this.logicalHeight / 2, 70, 0, Math.PI * 2);
    this.ctx.stroke();

    // Áreas
    this.ctx.strokeRect(0, 100, 150, 300);
    this.ctx.strokeRect(this.logicalWidth - 150, 100, 150, 300);
  }

  private drawGoals(): void {
    const goalHeight = this.goalBottomY - this.goalTopY;
    const netSize = 10; // Tamaño de los "cuadritos" de la red

    // Función auxiliar para dibujar la cuadrícula de la red
    const drawNetMesh = (startX: number, endX: number) => {
      this.ctx.beginPath();
      // Líneas verticales de la red
      for (let x = Math.min(startX, endX); x <= Math.max(startX, endX); x += netSize) {
        this.ctx.moveTo(x, this.goalTopY);
        this.ctx.lineTo(x, this.goalBottomY);
      }
      // Líneas horizontales de la red
      for (let y = this.goalTopY; y <= this.goalBottomY; y += netSize) {
        this.ctx.moveTo(startX, y);
        this.ctx.lineTo(endX, y);
      }
      this.ctx.stroke();
    };

    // --- Arco Izquierdo (Rojo) ---
    this.ctx.fillStyle = 'rgba(220, 20, 60, 0.1)';
    this.ctx.fillRect(-this.netDepth, this.goalTopY, this.netDepth, goalHeight);

    // 1. Dibujar la Malla interior
    this.ctx.strokeStyle = 'rgba(220, 20, 60, 0.4)'; // Color tenue para la malla
    this.ctx.lineWidth = 1;
    drawNetMesh(-this.netDepth, 0);

    // 2. Dibujar los Postes (Travesaño)
    this.ctx.strokeStyle = 'rgba(220, 20, 60, 0.9)'; // Color fuerte para los postes
    this.ctx.lineWidth = 4;
    this.ctx.beginPath();
    this.ctx.moveTo(0, this.goalTopY);
    this.ctx.lineTo(-this.netDepth, this.goalTopY);
    this.ctx.lineTo(-this.netDepth, this.goalBottomY);
    this.ctx.lineTo(0, this.goalBottomY);
    this.ctx.stroke();


    // --- Arco Derecho (Azul) ---
    this.ctx.fillStyle = 'rgba(65, 105, 225, 0.1)';
    this.ctx.fillRect(this.logicalWidth, this.goalTopY, this.netDepth, goalHeight);

    // 1. Dibujar la Malla interior
    this.ctx.strokeStyle = 'rgba(65, 105, 225, 0.4)';
    this.ctx.lineWidth = 1;
    drawNetMesh(this.logicalWidth, this.logicalWidth + this.netDepth);

    // 2. Dibujar los Postes (Travesaño)
    this.ctx.strokeStyle = 'rgba(65, 105, 225, 0.9)';
    this.ctx.lineWidth = 4;
    this.ctx.beginPath();
    this.ctx.moveTo(this.logicalWidth, this.goalTopY);
    this.ctx.lineTo(this.logicalWidth + this.netDepth, this.goalTopY);
    this.ctx.lineTo(this.logicalWidth + this.netDepth, this.goalBottomY);
    this.ctx.lineTo(this.logicalWidth, this.goalBottomY);
    this.ctx.stroke();
  }

  private drawEntities(gameState: any, myPlayerId: string | null): void {
    // Dibujar Jugadores
    for (const id in gameState.players) {
      const p = gameState.players[id];
      const isMe = id === myPlayerId;

      this.ctx.beginPath();
      this.ctx.arc(p.position.x, p.position.y, p.radius, 0, Math.PI * 2);
      this.ctx.fillStyle = isMe ? '#00b8ff' : '#ff1a1a';
      this.ctx.fill();
      this.ctx.lineWidth = 3;
      this.ctx.strokeStyle = '#ffffff';
      this.ctx.stroke();
    }

    // Dibujar Pelota
    const ball = gameState.ball;
    this.ctx.beginPath();
    this.ctx.arc(ball.position.x, ball.position.y, ball.radius, 0, Math.PI * 2);
    this.ctx.fillStyle = '#ffffff';
    this.ctx.fill();
    this.ctx.strokeStyle = '#000000';
    this.ctx.lineWidth = 1;
    this.ctx.stroke();
  }
}