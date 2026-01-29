# PHASE 7 — fdisk, lsblk, mount, umount (Storage Awareness)

Storage is the most important part of your system. If you don't understand where your data is, you don't own your computer. GUIs hide the complexity of "partitions" and "mount points" behind icons. We are going to see the reality.

### lsblk (List Block Devices)
Run this now. It shows you your disks, their partitions, and where they are "mounted."
```bash
lsblk -f
```
It gives you a tree view of your hardware. This is how you find out that your USB drive is `/dev/sdb1`.

### mount and umount
In Unix, you don't "open a drive." You "mount" a filesystem to a directory.
```bash
sudo mount /dev/sdb1 /mnt
```
Now, anything you put in `/mnt` is actually being written to your USB drive. When you're done:
```bash
sudo umount /mnt
```

### fdisk (The Surgeon's Knife)
This is a tool for creating and deleting partitions. 
```bash
sudo fdisk -l  # List all partition tables
```
**Warning:** `fdisk` can destroy all data on a disk in seconds. Never run a "write" command unless you are 100% sure.

### Why these tools matter
Because when your system won't boot, or a drive is "missing," a GUI can't help you. You need to be able to see exactly what the kernel sees.

### Why is it done this way?
The "Mount" model is superior to the "C: Drive" model. It allows you to have a single, unified tree of files even if those files are spread across five different physical disks, network shares, and encrypted containers.

### Why should you care?
Because managing your own backups and storage is the foundation of digital sovereignty. If you can't manually mount an encrypted drive, you're dependent on a developer's mercy.

### Safe inspection vs dangerous modification
`lsblk` and `fdisk -l` are safe. They just read information. `mount` is mostly safe. `fdisk [device]` and `mkfs` (make filesystem) are the dangerous ones. Treat them with respect.
