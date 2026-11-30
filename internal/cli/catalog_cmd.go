package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jwmoss/goveetl/internal/govee"
)

// The catalog is offline data shipped inside Govee Home, so these commands need
// no session and make no network calls.
func newCatalogCommand(rc *runtime) *cobra.Command {
	root := &cobra.Command{
		Use:   "catalog",
		Short: "Look up how Govee classifies a product SKU (offline data)",
	}
	root.AddCommand(newCatalogLookupCommand(rc))
	root.AddCommand(newCatalogListCommand(rc))
	root.AddCommand(newCatalogCategoriesCommand(rc))
	return root
}

func newCatalogLookupCommand(rc *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "lookup <sku>",
		Short: "Show category, group, goodsType and ic for one SKU",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			sku, ok := govee.LookupSku(args[0])
			if !ok {
				return fmt.Errorf("unknown SKU %q: the catalog covers %d SKUs from %s; try goveetl catalog list --match",
					args[0], len(govee.CatalogSKUs()), govee.CatalogSource())
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(sku)
			}
			rc.out.Table([]string{"SKU", "NAME", "CATEGORY", "GROUP", "GOODSTYPE", "IC"}, [][]string{{
				sku.SKU, sku.Name, sku.Category, sku.Group,
				strconv.Itoa(sku.GoodsType), strconv.Itoa(sku.IC),
			}})
			return nil
		},
	}
}

func newCatalogListCommand(rc *runtime) *cobra.Command {
	var category, match string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List catalog SKUs, optionally filtered",
		RunE: func(cmd *cobra.Command, args []string) error {
			rows := govee.SearchCatalog(match, 0)
			if category != "" {
				var kept []govee.Sku
				want := category
				for _, s := range rows {
					if strings.EqualFold(s.Category, want) {
						kept = append(kept, s)
					}
				}
				rows = kept
			}
			if limit > 0 && len(rows) > limit {
				rows = rows[:limit]
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(rows)
			}
			table := make([][]string, 0, len(rows))
			for _, s := range rows {
				table = append(table, []string{
					s.SKU, s.Name, s.Category, s.Group,
					strconv.Itoa(s.GoodsType), strconv.Itoa(s.IC),
				})
			}
			rc.out.Table([]string{"SKU", "NAME", "CATEGORY", "GROUP", "GOODSTYPE", "IC"}, table)
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "limit to one product category")
	cmd.Flags().StringVar(&match, "match", "", "case-insensitive match on SKU, name, category or group")
	cmd.Flags().IntVar(&limit, "limit", 0, "stop after this many SKUs")
	return cmd
}

func newCatalogCategoriesCommand(rc *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "categories",
		Short: "List product categories with their SKU counts",
		RunE: func(cmd *cobra.Command, args []string) error {
			cats := govee.CatalogCategories()
			if rc.out.IsJSON() {
				return rc.out.JSON(cats)
			}
			table := make([][]string, 0, len(cats))
			for _, c := range cats {
				table = append(table, []string{c.Name, strconv.Itoa(c.SkuCount)})
			}
			rc.out.Table([]string{"CATEGORY", "SKUS"}, table)
			return nil
		},
	}
}
