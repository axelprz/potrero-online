import { Component, ElementRef, OnInit, ViewChild, AfterViewInit, ChangeDetectorRef } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { WebsocketService } from './core/services/websocket.service';
import { GameRenderer } from '../game/engine/renderer';
import { InputManager } from '../game/engine/input';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class AppComponent implements OnInit, AfterViewInit {
  @ViewChild('gameCanvas') canvasRef!: ElementRef<HTMLCanvasElement>;
  
  private renderer!: GameRenderer;
  private inputManager!: InputManager;
  private lastStatus: string = 'PLAYING';
  private lastScoreRed: number = 0;
  private lastScoreBlue: number = 0;

  get gameState() {
    return this.wsService.latestGameState;
  }

  constructor(private wsService: WebsocketService, private cdr: ChangeDetectorRef) {}

  ngOnInit() {
    this.wsService.connect('ws://localhost:8080/ws');
  }

  ngAfterViewInit() {
    this.renderer = new GameRenderer(this.canvasRef.nativeElement);
    this.inputManager = new InputManager((newState) => {
      this.wsService.sendMessage('input', newState);
    });

    this.gameLoop();
  }

  private gameLoop = () => {
    if (this.wsService.latestGameState) {
      const state = this.wsService.latestGameState;
      
      // 1. El Canvas 2D siempre se redibuja a 60 FPS (Es muy rápido)
      this.renderer.render(state, this.wsService.myId);

      // 2. Lógica del HUD (Angular HTML): 
      // Solo forzamos la actualización si el estado o el marcador cambiaron.
      if (
        state.status !== this.lastStatus || 
        state.score.rojo !== this.lastScoreRed || 
        state.score.azul !== this.lastScoreBlue
      ) {
        // Actualizamos nuestra memoria
        this.lastStatus = state.status;
        this.lastScoreRed = state.score.rojo;
        this.lastScoreBlue = state.score.azul;
        
        // ¡Le avisamos a Angular que actualice el HTML! 
        // Esto hará que el cartel de GOL aparezca y desaparezca en el momento exacto.
        this.cdr.detectChanges(); 
      }
    }

    requestAnimationFrame(this.gameLoop);
  };
}