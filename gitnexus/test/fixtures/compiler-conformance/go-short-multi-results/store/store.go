package store

type Reader struct{ name string }

func (r *Reader) Close() string { return "reader" }

type Writer struct{ name string }

func (w *Writer) Close() string { return "writer" }

// Closer is the type a reused variable keeps.
type Closer interface{ Close() string }

func Pair() (*Reader, *Writer) { return &Reader{}, &Writer{} }

func Named() (r *Reader, w *Writer) { return &Reader{}, &Writer{} }

func Grouped() (first, second *Writer, err error) { return &Writer{}, &Writer{}, nil }

func Single() (w *Writer) { return &Writer{} }

func Last() (error, *Writer) { return nil, &Writer{} }

type Store struct{}

func (s *Store) Pair() (w *Writer, r *Reader) { return &Writer{}, &Reader{} }
