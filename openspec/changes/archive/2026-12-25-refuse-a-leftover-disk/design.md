# Design

The running StatefulSet proves where the data is, so its claim decides. With no StatefulSet, an old disk and a copy can both be there on purpose, so an existing new claim still passes.
