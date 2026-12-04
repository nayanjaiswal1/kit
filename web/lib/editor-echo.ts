export class EditorEcho {
  private pending: string[] = [];

  typed(value: string): void {
    this.pending.push(value);
  }

  isExternal(value: string): boolean {
    const at = this.pending.indexOf(value);
    this.pending = at === -1 ? [] : this.pending.slice(at + 1);
    return at === -1;
  }
}
