# Validação do Hub no Arch Linux

O job test-arch-vm compila os executáveis Go e os testes de integração antes de iniciar uma VM descartável. Para isolar o Hub, selecione validate_hub_install e deixe create_release desativado. A validação usa pacman, systemd, reinicialização e restauração de dados sintéticos. O teste de inicialização do Minecraft com Java roda em job separado e usa uma classe de prova.

Os scripts em tests/qemu são ferramentas do runner e da VM descartável. Nunca os execute no servidor. Consulte o [roteiro](hub-arch.md).
