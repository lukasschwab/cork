# cork [![GoDoc](https://godoc.org/github.com/lukasschwab/cork?status.svg)](https://godoc.org/github.com/lukasschwab/cork)

Package `cork` is a file event handler.

The watcher uses `syncthing/notify` for recursive filesystem notifications.
Callbacks and filters receive a `pkg/event.Event` with a path and portable
`notify` flags. Call `Watcher.Stop` to release its watches.

For a `watchman-make` alternative, see [`cork-make`](https://github.com/lukasschwab/cork/tree/master/cmd/cork-make).

![There's an ablative layer of cork on Minuteman II missiles.](https://user-images.githubusercontent.com/4955943/55370000-c1434f00-54ad-11e9-8d3a-11b710bc7912.jpg)

## To do

- [ ] `cork-make`: CLI man/help.
- [ ] `cork-make`: tests.
