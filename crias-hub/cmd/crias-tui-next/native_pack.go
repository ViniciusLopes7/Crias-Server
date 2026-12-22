package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"os"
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
	return s.ApplyNative(ctx, *p, func(ctx context.Context, file, dest string, index *instances.PackIndex) error {
		for dep := range index.Dependencies {
			if dep != "minecraft" && dep != "fabric-loader" && dep != "forge" && dep != "neoforge" && dep != "quilt-loader" {
				return errors.New("instâncias nativas aceitam apenas Vanilla, Fabric, Quilt, Forge ou NeoForge")
			}
		}
		h, err := instances.DetectHardware()
		if err != nil {
			return err
		}
		spec := provision.GameSpec{Game: "minecraft", Output: dest, Port: p.Spec.Game, SHA256: *base, InstallerVersion: *version}
		_, err = provision.InstallPack(ctx, spec, h, file, *digest, *optional, true)
		return err
	})
}
