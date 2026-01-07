package user

func deleteUser(repo Repository, id uint) error {
	return repo.Delete(id)
}