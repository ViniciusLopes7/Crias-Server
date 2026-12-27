package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

func nativePack(ctx context.Context, s *instances.Store, op string, args []string) (string, error) {
	f := flag.NewFlagSet(op, flag.ContinueOnError)
	pack := f.String("mrpack", "", "arquivo local")
	digest := f.String("pack-sha256", "", "SHA-256 do pacote")
	base := f.String("sha256", "", "SHA-256 da distribuição")
	version := f.String("installer-version", "", "instalador Fabric ou Quilt")
	optional := f.Bool("include-optional", false, "incluir opcionais")
	accept := f.Bool("accept-eula", false, "aceitar EULA")
	current := f.String("confirm", "", "geração atual para atualização")
	if err := f.Parse(args); err != nil {
		return "", err
	}
	if f.NArg() != 1 || !*accept || *pack == "" || (op == "update-native") != (*current != "") {
		return "", errors.New("informe pacote, aceite EULA e perfil para instalação ou -confirm GERAÇÃO e ID para atualização")
	}
	for _, v := range []string{*digest, *base} {
		if _, err := hex.DecodeString(v); len(v) != 64 || err != nil || strings.ToLower(v) != v {
			return "", errors.New("confira os dois SHA-256")
		}
	}
	info, err := os.Lstat(*pack)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 256<<20 {
		return "", errors.New("selecione MRPack regular de até 256 MiB")
	}
	p := &instances.Proposal{File: *pack, Hash: *digest, Accept: true, Current: *current}
	if op == "install-native" {
		p, err = s.Propose(f.Arg(0), *pack, true)
		if err != nil {
			return "", err
		}
		if p.Hash != *digest {
			return "", errors.New("MRPack alterado após revisão")
		}
	} else {
		entry := s.Entries[f.Arg(0)]
		if entry == nil {
			return "", errors.New("instância ausente")
		}
		p.Spec = entry.Server
	}
	return applyPack(ctx, s, *p, packPlan{base: *base, installer: *version, optional: *optional})
}

type packPlan struct {
	clean                   *provision.GameSpec
	details                 []string
	report                  *provision.PackReport
	base, installer, loader string
	downloads, skipped      int
	optional, quiet         bool
}

func previewPack(ctx context.Context, p *instances.Proposal, optional bool) (packPlan, error) {
	var plan packPlan
	root, err := os.MkdirTemp("", "hub-review-")
	if err != nil {
		return plan, err
	}
	defer os.RemoveAll(root)
	h, err := instances.DetectHardware()
	if err != nil {
		return plan, err
	}
	spec := provision.GameSpec{Game: "minecraft", Output: filepath.Join(root, "server"), Port: p.Spec.Game, InstallerVersion: p.InstallerVersion}
	r, err := provision.InstallPack(ctx, spec, h, p.File, p.Hash, optional, false)
	if err != nil {
		return plan, err
	}
	loader := strings.TrimSpace(r.Loader + " " + r.LoaderVersion)
	if loader == "" {
		loader = "Vanilla"
	}
	return packPlan{optional: optional, report: r.Pack, base: r.SHA256, installer: p.InstallerVersion, loader: loader, downloads: r.Pack.Downloads, skipped: r.Pack.OptionalSkipped, quiet: true}, nil
}

func applyPack(ctx context.Context, s *instances.Store, p instances.Proposal, plan packPlan) (string, error) {
	if len(plan.base) != 64 {
		return "", errors.New("revise a distribuição antes de instalar")
	}
	if plan.clean != nil {
		spec := *plan.clean
		if p.Hash != plan.base || spec.SHA256 != plan.base || p.Minecraft != spec.Version || p.Spec.Game != spec.Port {
			return "", errors.New("plano de instalação alterado")
		}
		return s.ApplyBase(ctx, p, spec.Loader, spec.LoaderVersion, func(ctx context.Context, dest string) error {
			h, err := instances.DetectHardware()
			if err != nil {
				return err
			}
			spec.Output = dest
			_, err = provision.InstallOfficial(ctx, spec, h, true)
			return err
		})
	}
	return s.ApplyNative(ctx, p, func(ctx context.Context, file, dest string, _ *instances.PackIndex) error {
		h, err := instances.DetectHardware()
		if err != nil {
			return err
		}
		spec := provision.GameSpec{Game: "minecraft", Output: dest, Port: p.Spec.Game, SHA256: plan.base, InstallerVersion: plan.installer, QuietInstaller: plan.quiet}
		if p.Current != "" {
			spec.ReuseDir, err = s.Path(p.Spec.ID)
			if err != nil {
				return err
			}
		}
		_, err = provision.InstallPack(ctx, spec, h, file, p.Hash, plan.optional, true)
		return err
	})
}
