package main

import (
	"errors"
	"fmt"
	"os"

	mbo "github.com/rorycl/mailboxoperator"
)

var exit func(code int) = os.Exit

func main() {

	// Parse the command-line options
	opts, err := ParseOptions()
	if err != nil {
		if _, ok := errors.AsType[ParserError](err); !ok {
			fmt.Println(err)
		}
		exit(1)
		return
	}
	defer func() {
		err := opts.Close()
		if err != nil {
			fmt.Println("file closing error:", err)
		}
	}()

	// Select error handling
	var errorHandler mbo.OperatorErrorHandler
	if opts.skipParsingErrors {
		errorHandler = mbo.OpErrPrintHandler
	} else {
		errorHandler = mbo.OpErrFatalHandler
	}

	// Initialise finder
	finder, err := NewFinder(opts)
	if err != nil {
		fmt.Println(err)
		exit(1)
		return
	}

	// Initialise mailbox operator
	mo, err := mbo.NewMailboxOperator(opts.mboxes, opts.maildirs, finder, errorHandler)
	if err != nil {
		fmt.Println(err)
		exit(1)
		return
	}

	// Perform the operation on all the emails
	err = mo.Operate()
	if err != nil {
		fmt.Println(err)
		exit(1)
		return
	}

	// Flush any final data for this finder and/or close the files.
	err = finder.Flush()
	if err != nil {
		fmt.Println("finder output error:", err)
		exit(1)
		return
	}

	// Print summary
	fmt.Println(finder.Summary())

}
