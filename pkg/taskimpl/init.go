package taskimpl

// NOTE: must import all packages that contain tasks so their init functions are called.
import (
	_ "nebula/pkg/taskimpl/dsg"
	_ "nebula/pkg/taskimpl/fnl"
	_ "nebula/pkg/taskimpl/foots"

	_ "nebula/pkg/taskimpl/hibbett"
	_ "nebula/pkg/taskimpl/nike"
	_ "nebula/pkg/taskimpl/retail/amazon"
	_ "nebula/pkg/taskimpl/retail/bestbuy"
	_ "nebula/pkg/taskimpl/retail/target"
	_ "nebula/pkg/taskimpl/retail/ticketmaster"
	_ "nebula/pkg/taskimpl/retail/walmart"
	_ "nebula/pkg/taskimpl/shop"
)
