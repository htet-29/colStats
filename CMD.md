## benchmark cpu

```
go test -bench . -benchtime=10x -run ^$ | tee benchresults00.txt
```

## profiling cpu

```
go test -bench . -benchtime=10x -run ^$ -cpuprofile cpu00.pprof
```

```
go tool pprof -http=:8080 cpu00.pprof
```

## benchmark memo

```
go test -bench . -benchtime=10x -run ^$ -benchmem | tee benchresults00m.txt
```

## profiling memory

```
go test -bench . -benchtime=10x -run ^$ -memprofile mem00.pprof
```

```
go tool pprof -alloc_space mem00.pprof
```

## Compare benchmarks

```
benchcmp benchresults00m.txt benchresults01m.txt
```

## Tracing

```
go test -bench . -benchtime=10x -run ^$ -trace trace01.out
```

```
go tool trace trace01.out
```
