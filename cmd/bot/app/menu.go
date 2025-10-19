package app

import (
	"github.com/Nebulabots/go-astilectron"
	"github.com/asticode/go-astikit"
)

func CreateMenu(w *astilectron.Window) error {
	editSubMenu := []*astilectron.MenuItemOptions{
		{Label: astikit.StrPtr("Undo"), Role: astilectron.MenuItemRoleUndo, Accelerator: astilectron.NewAccelerator("CommandOrControl+Z")},
		{Label: astikit.StrPtr("Redo"), Role: astilectron.MenuItemRoleRedo, Accelerator: astilectron.NewAccelerator("CommandOrControl+Y")},
		{Type: astilectron.MenuItemTypeSeparator},
		{Label: astikit.StrPtr("Cut"), Role: astilectron.MenuItemRoleCut, Accelerator: astilectron.NewAccelerator("CommandOrControl+X")},
		{Label: astikit.StrPtr("Copy"), Role: astilectron.MenuItemRoleCopy, Accelerator: astilectron.NewAccelerator("CommandOrControl+C")},
		{Label: astikit.StrPtr("Paste"), Role: astilectron.MenuItemRolePaste, Accelerator: astilectron.NewAccelerator("CommandOrControl+V")},
		{Label: astikit.StrPtr("Select All"), Role: astilectron.MenuItemRoleSelectAll, Accelerator: astilectron.NewAccelerator("CommandOrControl+A")},
	}

	// ...

	return w.NewMenu([]*astilectron.MenuItemOptions{
		{Label: astikit.StrPtr("Edit"), SubMenu: editSubMenu},
	}).Create()
}