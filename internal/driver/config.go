package driver

import (
	"errors"
	"fmt"
)

type Mode string

const (
	ModeController Mode = "controller"
	ModeNode       Mode = "node"
)

type Config struct {
	Endpoint string
	Mode     Mode
	NodeID   string
}

func (c Config) Validate() error {
	var err error
	if c.Endpoint == "" {
		err = errors.Join(err, errors.New("endpoint is required"))
	}
	if c.Mode != ModeController && c.Mode != ModeNode {
		err = errors.Join(
			err,
			fmt.Errorf(
				"invalid mode; must be %s or %s",
				ModeController, ModeNode,
			),
		)
	}
	if c.Mode == ModeNode && c.NodeID == "" {
		err = errors.Join(err, fmt.Errorf("in %s mode NodeID is required", c.Mode))
	}
	return err
}
