// SaveQueue runs saves one at a time and notices typing during a save. Two
// saves at once would both send the old stamp, so the second would look like
// a conflict; and text typed while a save runs isn't in what it wrote.
export class SaveQueue {
  private edits = 0;
  private last: Promise<unknown> = Promise.resolve();

  // edited is called on every change to the note.
  edited() {
    this.edits++;
  }

  // run starts job once the saves before it have finished. job is given a
  // function that reports whether nothing was edited since job started.
  run<T>(job: (upToDate: () => boolean) => Promise<T>): Promise<T> {
    const p = this.last.then(() => {
      const at = this.edits;
      return job(() => this.edits === at);
    });
    this.last = p.catch(() => {});
    return p;
  }
}
