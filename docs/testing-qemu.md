# Validação do Hub no Arch Linux

O job test-arch-vm compila os executáveis Go e os testes de integração antes de iniciar uma VM descartável. Para isolar o Hub, selecione validate_hub_install e deixe create_release desativado. A validação usa pacman, systemd, reinicialização e restauração de dados sintéticos. O teste de inicialização do Minecraft com Java roda em job separado e usa uma classe de prova.

Os scripts em tests/qemu são ferramentas do runner e da VM descartável. Nunca os execute no servidor. Consulte o [roteiro](hub-arch.md).

A VM da RC3 usa 3 GiB e duas vCPUs. O usuário ci executa o instalador autocontido duas vezes sem ferramentas no PATH. Os dois executáveis instalados devem coincidir byte a byte com os compilados. Duas unidades transitórias executam o controlador instalado sob limites de 1536 MiB e 75% de CPU e de 2048 MiB e 150% de CPU. O teste confere a reserva de 512 MiB, rejeita sobrecarga e aplica o plano exclusivo sem alterar a segunda instância. O log hub-install.log registra os valores obtidos. A prova de implantação usa uma classe Java local com resposta de status, sem baixar o Minecraft.
