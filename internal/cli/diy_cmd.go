package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jwmoss/goveetl/internal/govee"
)

func newDiyCommand(rc *runtime) *cobra.Command {
	root := &cobra.Command{
		Use:   "diy",
		Short: "Read saved DIY scenes and the colours they store",
	}
	root.AddCommand(newDiyListCommand(rc))
	root.AddCommand(newDiyShowCommand(rc))
	root.AddCommand(newDiyGroupsCommand(rc))
	return root
}

func newDiyListCommand(rc *runtime) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "list <device>:<sku>",
		Short: "List saved DIY scenes with colours, speed, and effect code",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseDeviceRef(args[0])
			if err != nil {
				return err
			}
			if err := rc.requireToken(); err != nil {
				return err
			}
			open, err := rc.openAPIClient()
			if err != nil {
				return err
			}
			list, err := open.Scenes(cmd.Context(), ref.Device, ref.Sku, true)
			if err != nil {
				return err
			}
			refs := govee.DiySceneOptions(list)
			if name != "" {
				refs = filterDiyRefs(refs, name)
			}
			if len(refs) == 0 {
				return fmt.Errorf("no saved DIY scenes for %s", ref.Sku)
			}
			app, err := rc.appClient(cmd.Context())
			if err != nil {
				return err
			}
			scenes, err := app.DiyScenes(cmd.Context(), ref.Sku, ref.Device, refs)
			if err != nil {
				return err
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(scenes)
			}
			for _, s := range scenes {
				if rc.out.IsPlain() {
					rc.out.Printf("%d\t%s\tspeed=%d\t%s\n", s.DiyID, s.Name, s.Program.Speed, strings.Join(s.Program.Colors, " "))
					continue
				}
				rc.out.Printf("%-10d %-20s speed=%-3d effect=%v colors=%d\n", s.DiyID, s.Name, s.Program.Speed, s.EffectCode, len(s.Program.Colors))
				rc.out.Printf("           %s\n", strings.Join(s.Program.Colors, " "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "only scenes whose name contains this text")
	return cmd
}

func newDiyShowCommand(rc *runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <diy-id> <device>:<sku>",
		Short: "Show one saved DIY scene, including the raw stored program",
		Args:  usageArgs(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("%w: diy id must be a number", errUsage)
			}
			ref, err := parseDeviceRef(args[1])
			if err != nil {
				return err
			}
			if err := rc.requireToken(); err != nil {
				return err
			}
			app, err := rc.appClient(cmd.Context())
			if err != nil {
				return err
			}
			scene, err := app.DiyScene(cmd.Context(), ref.Sku, ref.Device, 0, id)
			if err != nil {
				return err
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(scene)
			}
			rc.out.Printf("%d  %s\n", scene.DiyID, scene.Name)
			rc.out.Printf("  diyCode    %d\n", scene.DiyCode)
			rc.out.Printf("  effectCode %v\n", scene.EffectCode)
			rc.out.Printf("  speed      %d\n", scene.Program.Speed)
			rc.out.Printf("  colors     %s\n", strings.Join(scene.Program.Colors, " "))
			rc.out.Printf("  raw        %s\n", scene.Raw)
			return nil
		},
	}
	return cmd
}

func newDiyGroupsCommand(rc *runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "groups <sku>",
		Short: "List the DIY scene folders of a SKU (group -1 is the app Default)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rc.requireToken(); err != nil {
				return err
			}
			app, err := rc.appClient(cmd.Context())
			if err != nil {
				return err
			}
			groups, err := app.DiyGroups(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(groups)
			}
			for _, g := range groups {
				rc.out.Printf("%d\t%s\n", g.GroupID, g.GroupName)
			}
			return nil
		},
	}
	return cmd
}

func filterDiyRefs(refs []govee.DiyRef, name string) []govee.DiyRef {
	want := strings.ToLower(name)
	out := make([]govee.DiyRef, 0, len(refs))
	for _, ref := range refs {
		if strings.Contains(strings.ToLower(ref.Name), want) {
			out = append(out, ref)
		}
	}
	return out
}
