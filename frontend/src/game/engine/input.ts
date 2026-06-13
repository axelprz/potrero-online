export class InputManager {
  public state = {
    up: false,
    down: false,
    left: false,
    right: false,
    kick: false
  };

  private previousState = { ...this.state };

  private onChangeCallback: (state: any) => void;

  constructor(onChange: (state: any) => void) {
    this.onChangeCallback = onChange;
    this.initListeners();
  }

  private initListeners() {
    window.addEventListener('keydown', (e) => this.handleKey(e.code, true));
    window.addEventListener('keyup', (e) => this.handleKey(e.code, false));
  }

  private handleKey(keyCode: string, isPressed: boolean) {
    let changed = false;

    switch (keyCode) {
      case 'ArrowUp':
      case 'KeyW':
        if (this.state.up !== isPressed) { this.state.up = isPressed; changed = true; }
        break;
      case 'ArrowDown':
      case 'KeyS':
        if (this.state.down !== isPressed) { this.state.down = isPressed; changed = true; }
        break;
      case 'ArrowLeft':
      case 'KeyA':
        if (this.state.left !== isPressed) { this.state.left = isPressed; changed = true; }
        break;
      case 'ArrowRight':
      case 'KeyD':
        if (this.state.right !== isPressed) { this.state.right = isPressed; changed = true; }
        break;
      case 'Space':
      case 'KeyX':
        if (this.state.kick !== isPressed) { this.state.kick = isPressed; changed = true; }
        break;
    }

    if (changed) {
      this.onChangeCallback(this.state);
    }
  }
}